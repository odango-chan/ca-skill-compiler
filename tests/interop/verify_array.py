"""Consume the Go-produced optional-array wire wrapper from Python.

A bare proto repeated field cannot distinguish "field absent" from "present but
empty". The Go Compiler therefore lowers an optional array to a presence
wrapper message whose single repeated field carries the items. This script
loads the standard FileDescriptorSet and the standard cel.expr.CheckedExpr
payloads produced by the Go core and checks Missing, Empty and NonEmpty from
the Python side without rebuilding the wrapper type.
"""

import json
import sys

from google.protobuf import any_pb2, descriptor_pb2, descriptor_pool, message_factory
from google.protobuf import __version__ as protobuf_version
from cel_expr_python import cel

INPUT_MESSAGE = "connectionagent.ca.sl.v1.Input"
EVENT_MESSAGE = "connectionagent.ca.sl.v1.Event"
FIELD_NAME = "optionalArray"

# Program order matches the Go test: presence, non-empty with presence guard.
EXPECTED = [
    {"missing": False, "empty": True, "non-empty": True},
    {"missing": False, "empty": False, "non-empty": True},
]


def load_pool(types_path):
    with open(types_path, "rb") as handle:
        descriptor_set = descriptor_pb2.FileDescriptorSet.FromString(handle.read())
    pool = descriptor_pool.DescriptorPool()
    for file_proto in descriptor_set.file:
        pool.AddSerializedFile(file_proto.SerializeToString())
    return pool


def load_program(env, checked_path):
    with open(checked_path, "rb") as handle:
        wrapped = any_pb2.Any.FromString(handle.read())
    expected_type_url = "type.googleapis.com/cel.expr.CheckedExpr"
    if wrapped.type_url != expected_type_url:
        raise AssertionError(f"type URL {wrapped.type_url!r} != {expected_type_url!r}")
    return env.deserialize(wrapped.SerializeToString())


def main() -> int:
    types_path, checked_paths = sys.argv[1], sys.argv[2:]
    if len(checked_paths) != len(EXPECTED):
        raise AssertionError(f"expected {len(EXPECTED)} checked programs, got {len(checked_paths)}")

    pool = load_pool(types_path)
    input_descriptor = pool.FindMessageTypeByName(INPUT_MESSAGE)
    event_descriptor = pool.FindMessageTypeByName(EVENT_MESSAGE)
    Input = message_factory.GetMessageClass(input_descriptor)
    Event = message_factory.GetMessageClass(event_descriptor)

    field = input_descriptor.fields_by_name[FIELD_NAME]
    if field.message_type is None or not field.has_presence:
        raise AssertionError(f"{FIELD_NAME} is not lowered to an optional wrapper message")
    Wrapper = message_factory.GetMessageClass(field.message_type)
    items = field.message_type.fields_by_name.get("items")
    if items is None or not items.is_repeated:
        raise AssertionError("optional array wrapper does not expose repeated items")

    env = cel.NewEnv(
        descriptor_pool=pool,
        variables={
            "input": cel.Type(INPUT_MESSAGE),
            "event": cel.Type(EVENT_MESSAGE),
        },
    )
    event = Event(type="nsmf.create-sm-context")
    states = {
        # Missing: the wrapper field is absent.
        "missing": Input(),
        # Present but empty: the wrapper exists with zero items.
        "empty": Input(optionalArray=Wrapper()),
        # Present with elements.
        "non-empty": Input(optionalArray=Wrapper(items=["a"])),
    }

    results = []
    for index, checked_path in enumerate(checked_paths):
        expression = load_program(env, checked_path)
        for state_name, message in states.items():
            if message.HasField(FIELD_NAME) != (state_name != "missing"):
                raise AssertionError(f"{state_name} did not encode the intended presence")
            activation = env.Activation({"input": message, "event": event})
            actual = expression.eval(activation).plain_value()
            expected = EXPECTED[index][state_name]
            if actual != expected:
                raise AssertionError(f"program {index} state {state_name}: {actual!r} != {expected!r}")
            results.append({"program": index, "state": state_name, "expected": expected, "actual": actual})

    print(json.dumps({
        "status": "PASS",
        "python": sys.version.split()[0],
        "protobuf": protobuf_version,
        "field": FIELD_NAME,
        "wrapper": field.message_type.full_name,
        "evaluations": len(results),
    }))
    return 0


if __name__ == "__main__":
    sys.exit(main())