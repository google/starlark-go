// Copyright 2026 The Bazel Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package starlark

import (
	"fmt"

	"go.starlark.net/syntax"
)

// A TypeAlias is the marker value bound by a type alias statement
// ex: "type Numeric = int | float".
type TypeAlias struct {
	Name string
}

func (a *TypeAlias) String() string { return "<typealias " + a.Name + ">" }
func (a *TypeAlias) Type() string   { return "typealias" }
func (a *TypeAlias) Freeze()        {}
func (a *TypeAlias) Truth() Bool    { return True }

func (a *TypeAlias) Hash() (uint32, error) { return hashString(a.Name), nil }

func (a *TypeAlias) CompareSameType(op syntax.Token, y Value, depth int) (bool, error) {
	switch op {
	case syntax.EQL:
		return a.Name == y.(*TypeAlias).Name, nil
	case syntax.NEQ:
		return a.Name != y.(*TypeAlias).Name, nil
	}
	return false, fmt.Errorf("%s %s %s not implemented", a.Type(), op, y.Type())
}
