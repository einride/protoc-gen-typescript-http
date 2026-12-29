package plugin

import (
	"testing"

	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

func TestNamedTypeFromFieldUint64AndFixed64(t *testing.T) {
	t.Parallel()
	fdp := &descriptorpb.FileDescriptorProto{
		Name:    protoString("test.proto"),
		Package: protoString("example.v1"),
		Syntax:  protoString("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			{
				Name: protoString("Reply"),
				Field: []*descriptorpb.FieldDescriptorProto{
					{
						Name:     protoString("id"),
						Number:   protoInt32(1),
						Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
						Type:     descriptorpb.FieldDescriptorProto_TYPE_FIXED64.Enum(),
						JsonName: protoString("id"),
					},
					{
						Name:     protoString("user_id"),
						Number:   protoInt32(2),
						Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
						Type:     descriptorpb.FieldDescriptorProto_TYPE_UINT64.Enum(),
						JsonName: protoString("userId"),
					},
					{
						Name:     protoString("count"),
						Number:   protoInt32(3),
						Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
						Type:     descriptorpb.FieldDescriptorProto_TYPE_INT32.Enum(),
						JsonName: protoString("count"),
					},
				},
			},
		},
	}

	fd, err := protodesc.NewFile(fdp, nil)
	if err != nil {
		t.Fatalf("protodesc.NewFile: %v", err)
	}
	msg := fd.Messages().ByName("Reply")
	pkg := protoreflect.FullName("example.v1")

	cases := []struct {
		field string
		want  string
	}{
		{field: "id", want: "string"},
		{field: "user_id", want: "string"},
		{field: "count", want: "number"},
	}

	for _, tc := range cases {
		got := typeFromField(pkg, msg.Fields().ByName(protoreflect.Name(tc.field))).Reference()
		if got != tc.want {
			t.Errorf("field %q: got TypeScript type %q, want %q", tc.field, got, tc.want)
		}
	}
}

func protoString(s string) *string { return &s }
func protoInt32(n int32) *int32    { return &n }
