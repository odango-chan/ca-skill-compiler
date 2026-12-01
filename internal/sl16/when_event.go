package sl16

// CA-SL 1.6.0 event-only when compilation.
//
// The event type environment is a real protobuf message descriptor, not a
// dynamic map: this is what makes an unknown member such as `event.id` a static
// type error instead of a silently-typed dynamic access. The checked program is
// the standard cel.expr.CheckedExpr wrapped in google.protobuf.Any with the
// frozen type URL, and the descriptor set is the standard
// google.protobuf.FileDescriptorSet. Both are encoded with deterministic
// protobuf marshalling.
//
// Input-typed when (requestSchema/input) is a later slice: it needs the G.4 /
// OAS3 Schema type lowering and is intentionally not claimed here.

import (
	"fmt"

	"cel.dev/cel-go/cel"
	"cel.dev/cel-go/common/ast"
	celpb "cel.dev/expr"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
	"google.golang.org/protobuf/types/known/anypb"
)

const (
	// EventMessageName is the CEL-visible Host event message.
	EventMessageName = "connectionagent.ca.sl.v1.Event"
	// CheckedExprTypeURL is the frozen Any type URL.
	CheckedExprTypeURL = "type.googleapis.com/cel.expr.CheckedExpr"
)

// WhenProgram is one compiled when expression.
type WhenProgram struct {
	SourcePath      string
	Expression      string
	InputReferenced bool
	CheckedExpr     *anypb.Any
	DescriptorSet   *descriptorpb.FileDescriptorSet
	CheckedExprWire []byte
	DescriptorWire  []byte
}

func eventFileDescriptor() *descriptorpb.FileDescriptorProto {
	return &descriptorpb.FileDescriptorProto{
		Name:    proto.String("connectionagent/ca/sl/v1/event.proto"),
		Package: proto.String("connectionagent.ca.sl.v1"),
		Syntax:  proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{{
			Name: proto.String("Event"),
			Field: []*descriptorpb.FieldDescriptorProto{{
				Name:     proto.String("type"),
				Number:   proto.Int32(1),
				Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
				Type:     descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(),
				JsonName: proto.String("type"),
			}},
		}},
	}
}

// EventFileDescriptor exposes the event descriptor for descriptor-set assembly.
func EventFileDescriptor() *descriptorpb.FileDescriptorProto { return eventFileDescriptor() }

func eventEnvironment() (*cel.Env, error) {
	file, err := protodesc.NewFile(eventFileDescriptor(), nil)
	if err != nil {
		return nil, err
	}
	message := dynamicpb.NewMessage(file.Messages().Get(0))
	return cel.NewEnv(
		cel.Types(message),
		cel.Variable("event", cel.ObjectType(EventMessageName)),
	)
}

// CompileEventOnlyWhen compiles one when expression whose only free variable is
// event.type. It returns CEL_INVALID diagnostics with the exact source position
// on any parse, type, result-type or subset violation.
func CompileEventOnlyWhen(expression string, source Ref) (*WhenProgram, []Diagnostic) {
	diagnostic := func(message string) []Diagnostic {
		return []Diagnostic{{
			Severity: "error", Phase: "C_STATIC", Code: "CEL_INVALID",
			Path: source.Path, Line: source.Line, Column: source.Column, Message: message,
		}}
	}
	if expression == "" {
		return nil, diagnostic("when must be a non-empty CEL expression")
	}
	env, err := eventEnvironment()
	if err != nil {
		return nil, diagnostic("CEL event environment could not be created: " + err.Error())
	}
	checked, issues := env.Compile(expression)
	if issues != nil && issues.Err() != nil {
		return nil, diagnostic("when is not statically valid: " + issues.Err().Error())
	}
	if checked.OutputType() != cel.BoolType {
		return nil, diagnostic("when must have a statically boolean result")
	}
	if problem := whenSubsetViolation(checked.NativeRep().Expr()); problem != "" {
		return nil, diagnostic(problem)
	}
	// cel-go still emits the legacy google.api.expr.v1alpha1.CheckedExpr. The
	// frozen /2 Any type URL is cel.expr.CheckedExpr (EC02 section 4.1), and the
	// two message schemas share field numbers, so the legacy message is converted
	// at the wire level instead of being published under the wrong type URL.
	legacyChecked, err := cel.AstToCheckedExpr(checked)
	if err != nil {
		return nil, diagnostic("checked expression could not be emitted: " + err.Error())
	}
	legacyWire, err := proto.MarshalOptions{Deterministic: true}.Marshal(legacyChecked)
	if err != nil {
		return nil, diagnostic("checked expression could not be encoded: " + err.Error())
	}
	checkedExpr := &celpb.CheckedExpr{}
	if err := proto.Unmarshal(legacyWire, checkedExpr); err != nil {
		return nil, diagnostic("checked expression could not be converted to cel.expr.CheckedExpr: " + err.Error())
	}
	// anypb.New marshals its payload with the default (map-order unstable) encoder,
	// so the Any is assembled from an explicitly deterministic payload instead.
	checkedPayload, err := proto.MarshalOptions{Deterministic: true}.Marshal(checkedExpr)
	if err != nil {
		return nil, diagnostic("checked expression encoding failed: " + err.Error())
	}
	wrapped := &anypb.Any{TypeUrl: CheckedExprTypeURL, Value: checkedPayload}
	if wrapped.TypeUrl != CheckedExprTypeURL {
		return nil, diagnostic("unexpected CheckedExpr type URL: " + wrapped.TypeUrl)
	}
	descriptorSet := &descriptorpb.FileDescriptorSet{File: []*descriptorpb.FileDescriptorProto{eventFileDescriptor()}}

	checkedWire, err := proto.MarshalOptions{Deterministic: true}.Marshal(wrapped)
	if err != nil {
		return nil, diagnostic("checked expression encoding failed: " + err.Error())
	}
	descriptorWire, err := proto.MarshalOptions{Deterministic: true}.Marshal(descriptorSet)
	if err != nil {
		return nil, diagnostic("descriptor set encoding failed: " + err.Error())
	}
	return &WhenProgram{
		SourcePath:      source.Path,
		Expression:      expression,
		CheckedExpr:     wrapped,
		DescriptorSet:   descriptorSet,
		CheckedExprWire: checkedWire,
		DescriptorWire:  descriptorWire,
	}, nil
}

// whenSubsetViolation walks the typed CEL AST against the 1.6.0 author profile.
// It rejects everything the profile does not list: arithmetic, dynamic index,
// slices, object construction, macros/comprehensions, method calls and
// undeclared functions.
func whenSubsetViolation(expression ast.Expr) string {
	if expression == nil {
		return "CEL expression is empty"
	}
	switch expression.Kind() {
	case ast.LiteralKind, ast.IdentKind:
		return ""
	case ast.SelectKind:
		selectExpression := expression.AsSelect()
		if selectExpression.FieldName() == "" {
			return "CEL dynamic member access is not allowed"
		}
		return whenSubsetViolation(selectExpression.Operand())
	case ast.CallKind:
		call := expression.AsCall()
		if call.IsMemberFunction() {
			return "CEL method calls are not allowed in CA-SL 1.6.0 when"
		}
		switch call.FunctionName() {
		case "_&&_", "_||_", "!_", "_==_", "_!=_", "_<_", "_<=_", "_>_", "_>=_", "size", "has":
		default:
			return fmt.Sprintf("CEL function %q is not allowed in CA-SL 1.6.0 when", call.FunctionName())
		}
		for _, argument := range call.Args() {
			if problem := whenSubsetViolation(argument); problem != "" {
				return problem
			}
		}
		return ""
	case ast.ListKind, ast.MapKind, ast.StructKind:
		return "CEL object construction is not allowed in CA-SL 1.6.0 when"
	case ast.ComprehensionKind:
		return "CEL macros and comprehensions are not allowed in CA-SL 1.6.0 when"
	default:
		return "CEL construct is outside the CA-SL 1.6.0 when profile"
	}
}

// EventDescriptorMessages is a small helper for consumers that need the event
// message descriptor from the descriptor set.
func EventDescriptorMessages(set *descriptorpb.FileDescriptorSet) ([]protoreflect.Name, error) {
	names := []protoreflect.Name{}
	files, err := protodesc.NewFiles(set)
	if err != nil {
		return nil, err
	}
	files.RangeFiles(func(file protoreflect.FileDescriptor) bool {
		messages := file.Messages()
		for index := 0; index < messages.Len(); index++ {
			names = append(names, messages.Get(index).Name())
		}
		return true
	})
	return names, nil
}
