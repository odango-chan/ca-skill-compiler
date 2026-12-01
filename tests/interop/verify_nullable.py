"""Consume the Go-produced nullable [T, "null"] lowering from Python.

The Go Compiler lowers a nullable Request Schema field to a proto2 wrapper
message whose oneof distinguishes Explicit Null from a concrete Value, and
Missing stays the absence of the wrapper. This script loads the standard
FileDescriptorSet and the three standard cel.expr.CheckedExpr payloads produced
by the Go core, builds the three input states, and checks that every program
reports the same answer as the Go side.

It never parses CEL source and never rebuilds the wrapper type: the wrapper is
discovered from the generated descriptor set, exactly like the Python Runtime
would.
"""

import json
import sys

from google.protobuf import any_pb2, descriptor_pb2, descriptor_pool, message_factory
from google.protobuf import __version__ as protobuf_version
from cel_expr_python import cel

INPUT_MESSAGE = "connectionagent.ca.sl.v1.Input"
EVENT_MESSAGE = "connectionagent.ca.sl.v1.Event"
FIELD_NAME = "optionalField"

# Program order matches the Go test: presence, explicit null, guarded value.
EXPECTED = [
    {"missing": False, "explicit-null": True, "value": True},
    {"missing": False, "explicit-null": True, "value": False},
    {"missing": False, "explicit-null": False, "value": True},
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
    if field.message_type is None:
        raise AssertionError(f"{FIELD_NAME} is not lowered to a wrapper message")
    Wrapper = message_factory.GetMessageClass(field.message_type)
    if field.message_type.oneofs_by_name.get("state") is None:
        raise AssertionError("wrapper does not expose the state oneof")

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
        "missing": Input(id="1"),
        # Explicit Null: the wrapper is present and selects the is_null branch.
        "explicit-null": Input(id="1", optionalField=Wrapper(is_null=True)),
        # Concrete Value: the wrapper is present and selects the value branch.
        "value": Input(id="1", optionalField=Wrapper(value="INITIAL_REQUEST")),
    }

    results = []
    for index, checked_path in enumerate(checked_paths):
        expression = load_program(env, checked_path)
        for state_name, message in states.items():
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