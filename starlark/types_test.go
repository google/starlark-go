// Copyright 2026 The Bazel Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package starlark_test

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

func TestTypeAnnotationsExec(t *testing.T) {
	opts := &syntax.FileOptions{TypeAnnotations: true}
	thread := &starlark.Thread{Name: "types"}
	const src = `
type Numeric = int | float
type Pair[K, V] = dict[K, V]
x: Numeric = 1
y: Numeric
y = 2
z: int = "not an int"
def f(v: int) -> int:
    return cast(int, v)
def g[T](v: T) -> T:
    return v
result = [x, y, z, f(3), g(7), type(Numeric), type(Pair)]
`
	globals, err := starlark.ExecFileOptions(opts, thread, "types.star", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	const want = `[1, 2, "not an int", 3, 7, "typealias", "typealias"]`
	if got := globals["result"].String(); got != want {
		t.Errorf("result = %s, want %s", got, want)
	}
	for _, name := range []string{"Numeric", "Pair"} {
		alias, ok := globals[name].(*starlark.TypeAlias)
		if !ok {
			t.Errorf("%s = %T, want *starlark.TypeAlias", name, globals[name])
			continue
		}
		if alias.Name != name {
			t.Errorf("%s.Name = %q, want %q", name, alias.Name, name)
		}
	}
}

func TestTypeAnnotationsUnassigned(t *testing.T) {
	opts := &syntax.FileOptions{TypeAnnotations: true}
	for _, test := range []struct {
		name, src, want string
	}{
		{
			"local",
			"def f():\n    x: int\n    return x\nf()\n",
			"local variable x referenced before assignment",
		},
		{
			"global",
			"x: int\n_ = x\n",
			"global variable x referenced before assignment",
		},
		{
			"cell",
			"def f():\n    x: int\n    def g():\n        return x\n    return g()\nf()\n",
			"local variable x referenced before assignment",
		},
	} {
		thread := &starlark.Thread{Name: test.name}
		_, err := starlark.ExecFileOptions(opts, thread, test.name+".star", test.src, nil)
		if err == nil {
			t.Errorf("%s: exec succeeded, want error %q", test.name, test.want)
			continue
		}
		if got := err.Error(); !strings.Contains(got, test.want) {
			t.Errorf("%s: error = %q, want substring %q", test.name, got, test.want)
		}
	}
}
