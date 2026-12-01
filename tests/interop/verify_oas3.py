"""Consume the Go-produced external OpenAPI 3.0 input typing from Python.

The Go Compiler analyses the pinned OAS 3.0 requestSchema closure and emits the
same standard FileDescriptorSet + cel.expr.CheckedExpr pair it emits for a local
G.4 root. This script loads those two standard protobufs without parsing any CEL
source, builds explicit input states from the generated descriptor and checks the
three programs of the Go test.

The point is that 07d typing is not a Go-only interpretation: a Python consumer
that only sees the descriptor set can evaluate the same program with the same
three-state semantics.
"""

import json
import sys

from google.protobuf import any_pb2, descriptor_pb2, descriptor_pool, message_factory
from google.protobuf import __version__ as protobuf_version
from cel_expr_python import cel

INPUT_MESSAGE = "connectionagent.ca.sl.v1.Input"
EVENT_MESSAGE = "connectionagent.ca.sl.v1.Event"

# Program order matches the Go test:
#   0: guarded optional enum
#   1: nullable presence + explicit null
#   2: required scalar
EXPECTED = [
    # requestType is optional: absent -> false, INITIAL_REQUEST -> true.
    {"missing": False, "initial": True, "null-note": False},
    # optionalNote is nullable: absent -> false, explicit null -> true,
    # concrete value -> false.
    {"missing": False, "initial": False, "null-note": True},
    # supi is required and always present in these states.
    {"missing": True, "initial": True, "null-note": True},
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


def nullable_wrapper(input_descriptor, name):
    field = input_descriptor.fields_by_name.get(name)
    if field is None or field.message_type is None:
        raise AssertionError(f"{name} is not lowered to a wrapper message")
    if field.message_type.oneofs_by_name.get("state") is None:
        raise AssertionError(f"{name} wrapper does not expose the state oneof")
    return message_factory.GetMessageClass(field.message_type)


def main() -> int:
    types_path, checked_paths = sys.argv[1], sys.argv[2:]
    if len(checked_paths) != len(EXPECTED):
        raise AssertionError(f"expected {len(EXPECTED)} checked programs, got {len(checked_paths)}")

    pool = load_pool(types_path)
    input_descriptor = pool.FindMessageTypeByName(INPUT_MESSAGE)
    event_descriptor = pool.FindMessageTypeByName(EVENT_MESSAGE)
    Input = message_factory.GetMessageClass(input_descriptor)
    Event = message_factory.GetMessageClass(event_descriptor)
    Note = nullable_wrapper(input_descriptor, "optionalNote")

    env = cel.NewEnv(
        descriptor_pool=pool,
        variables={
            "input": cel.Type(INPUT_MESSAGE),
            "event": cel.Type(EVENT_MESSAGE),
        },
    )
    event = Event(type="nsmf.create-sm-context")
    states = {
        # The required field is present; the optional and nullable ones are not.
        "missing": Input(supi="1"),
        # Optional enum present, concrete nullable value.
        "initial": Input(supi="1", requestType="INITIAL_REQUEST", optionalNote=Note(value="note")),
        # Optional enum absent, nullable field explicitly null.
        "null-note": Input(supi="1", optionalNote=Note(is_null=True)),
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
        "inputMessage": INPUT_MESSAGE,
        "nullableWrapper": Note.DESCRIPTOR.full_name,
        "evaluations": len(results),
    }))
    return 0


if __name__ == "__main__":
    sys.exit(main())
