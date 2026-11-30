"""Consume a Go-produced CA-SL 1.6.0 when artifact without recompiling CEL.

Pinned environment: CPython 3.14.6, cel-expr-python 0.1.4, protobuf 7.36.2.
The script only loads the standard FileDescriptorSet and the standard
cel.expr.CheckedExpr payload from the google.protobuf.Any; it never parses the
CEL source string.
"""

import json
import sys

from google.protobuf import any_pb2, descriptor_pb2, descriptor_pool, message_factory
from google.protobuf import __version__ as protobuf_version
from cel_expr_python import cel


def main() -> int:
    checked_path, types_path = sys.argv[1], sys.argv[2]
    with open(types_path, "rb") as handle:
        descriptor_set = descriptor_pb2.FileDescriptorSet.FromString(handle.read())
    pool = descriptor_pool.DescriptorPool()
    for file_proto in descriptor_set.file:
        pool.AddSerializedFile(file_proto.SerializeToString())

    event_descriptor = pool.FindMessageTypeByName("connectionagent.ca.sl.v1.Event")
    input_descriptor = pool.FindMessageTypeByName("connectionagent.ca.sl.v1.Input")
    Event = message_factory.GetMessageClass(event_descriptor)
    Input = message_factory.GetMessageClass(input_descriptor)

    env = cel.NewEnv(
        descriptor_pool=pool,
        variables={
            "event": cel.Type("connectionagent.ca.sl.v1.Event"),
            "input": cel.Type("connectionagent.ca.sl.v1.Input"),
        },
    )

    with open(checked_path, "rb") as handle:
        wrapped = any_pb2.Any.FromString(handle.read())
    expected_type_url = "type.googleapis.com/cel.expr.CheckedExpr"
    if wrapped.type_url != expected_type_url:
        raise AssertionError(f"type URL {wrapped.type_url!r} != {expected_type_url!r}")

    # cel-expr-python 0.1.4 consumes the serialized Any envelope; the payload is
    # the standard cel.expr.CheckedExpr and is never re-parsed from CEL source.
    expression = env.deserialize(wrapped.SerializeToString())
    cases = [
        (
            "guarded matching requestType",
            {"event": Event(type="nsmf.create-sm-context"), "input": Input(id="1", requestType="INITIAL_REQUEST")},
            True,
        ),
        (
            "guarded missing optional",
            {"event": Event(type="nsmf.create-sm-context"), "input": Input(id="1")},
            False,
        ),
        (
            "event type mismatch",
            {"event": Event(type="namf.other"), "input": Input(id="1", requestType="INITIAL_REQUEST")},
            False,
        ),
    ]
    results = []
    for name, data, expected in cases:
        activation = env.Activation(data)
        actual = expression.eval(activation).plain_value()
        if actual != expected:
            raise AssertionError(f"{name}: {actual!r} != {expected!r}")
        results.append({"case": name, "expected": expected, "actual": actual})

    print(json.dumps({
        "status": "PASS",
        "python": sys.version.split()[0],
        "protobuf": protobuf_version,
        "typeUrl": wrapped.type_url,
        "cases": results,
    }))
    return 0


if __name__ == "__main__":
    sys.exit(main())