// Copyright 2026 The Bazel Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package proto_test

import (
	"testing"

	"go.starlark.net/lib/proto"
	"google.golang.org/protobuf/types/known/structpb"
)

// TestUnknownEnumValue checks that a number that has no
// descriptor in an open enum is represented as an int.
func TestUnknownEnumValue(t *testing.T) {
	desc := (*structpb.Value)(nil).ProtoReflect().Descriptor()
	for _, test := range []struct{ text, field, msg string }{
		{"null_value: 0", "NullValue.NULL_VALUE", "google.protobuf.Value(null_value=NullValue.NULL_VALUE)"},
		{"null_value: 7", "7", "google.protobuf.Value(null_value=7)"},
	} {
		m, err := proto.UnmarshalText(desc, []byte(test.text))
		if err != nil {
			t.Fatal(err)
		}
		v, err := m.Attr("null_value")
		if err != nil {
			t.Fatal(err)
		}
		if got := v.String(); got != test.field {
			t.Errorf("%s: got field %s, want %s", test.text, got, test.field)
		}
		if got := m.String(); got != test.msg {
			t.Errorf("%s: got message %s, want %s", test.text, got, test.msg)
		}
	}
}
