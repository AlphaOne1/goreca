// SPDX-FileCopyrightText: 2010 The Go Authors.
// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: BSD-3-Clause

// This file is a port of cmd/gofmt/simplify.go (and the match function of
// cmd/gofmt/rewrite.go) from the Go distribution. It implements the
// transformations of "gofmt -s", which are not exposed by go/format. The
// structure was adapted to satisfy the linters of goreca's "high" level.

package fmtcheck

import (
	"go/ast"
	"go/token"
	"reflect"
)

type simplifier struct{}

func (s simplifier) Visit(node ast.Node) ast.Visitor {
	switch typed := node.(type) {
	case *ast.CompositeLit:
		if s.compositeLit(typed) {
			// node was simplified - stop walk (there are no subnodes to simplify)
			return nil
		}
	case *ast.SliceExpr:
		sliceExpr(typed)
	case *ast.RangeStmt:
		rangeStmt(typed)
	}

	return s
}

// rangeStmt simplifies
//   - a range of the form "for x, _ = range v {...}" to "for x = range v {...}"
//   - a range of the form "for _ = range v {...}" to "for range v {...}"
func rangeStmt(stmt *ast.RangeStmt) {
	if isBlank(stmt.Value) {
		stmt.Value = nil
	}

	if isBlank(stmt.Key) && stmt.Value == nil {
		stmt.Key = nil
	}
}

// compositeLit simplifies array, slice, and map composite literals. It
// reports whether the literal was handled.
func (s simplifier) compositeLit(outer *ast.CompositeLit) bool {
	var keyType, eltType ast.Expr

	switch typ := outer.Type.(type) {
	case *ast.ArrayType:
		eltType = typ.Elt
	case *ast.MapType:
		keyType = typ.Key
		eltType = typ.Value
	}

	if eltType == nil {
		return false
	}

	var keyValue reflect.Value
	if keyType != nil {
		keyValue = reflect.ValueOf(keyType)
	}

	eltValue := reflect.ValueOf(eltType)

	for i, elt := range outer.Elts {
		eltPtr := &outer.Elts[i]
		// look at value of indexed/named elements
		if pair, ok := elt.(*ast.KeyValueExpr); ok {
			if keyType != nil {
				s.simplifyLiteral(keyValue, keyType, pair.Key, &pair.Key)
			}

			elt = pair.Value
			eltPtr = &pair.Value
		}

		s.simplifyLiteral(eltValue, eltType, elt, eltPtr)
	}

	return true
}

// sliceExpr simplifies a slice expression of the form s[a:len(s)] to s[a:]
// if s is "simple enough" (for now we only accept identifiers).
func sliceExpr(expr *ast.SliceExpr) {
	if expr.Max != nil {
		// - 3-index slices always require the 2nd and 3rd index
		return
	}

	slice, _ := expr.X.(*ast.Ident)
	if slice == nil {
		return
	}

	// the high expression must be a call of len with a single argument
	call, _ := expr.High.(*ast.CallExpr)
	if call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return
	}

	if fun, _ := call.Fun.(*ast.Ident); fun == nil || fun.Name != "len" {
		return
	}

	// the len argument must be the array/slice object
	if arg, _ := call.Args[0].(*ast.Ident); arg != nil && arg.Name == slice.Name {
		expr.High = nil
	}
}

func (s simplifier) simplifyLiteral(typ reflect.Value, astType, elt ast.Expr, eltPtr *ast.Expr) {
	ast.Walk(s, elt) // simplify elt

	// if the element is a composite literal and its literal type
	// matches the outer literal's element type exactly, the inner
	// literal type may be omitted
	if inner, ok := elt.(*ast.CompositeLit); ok && match(typ, reflect.ValueOf(inner.Type)) {
		inner.Type = nil
	}

	// if the outer literal's element type is a pointer type *T
	// and the element is & of a composite literal of type T,
	// the inner &T may be omitted.
	ptr, ok := astType.(*ast.StarExpr)
	if !ok {
		return
	}

	if inner := addressedLiteral(elt); inner != nil && match(reflect.ValueOf(ptr.X), reflect.ValueOf(inner.Type)) {
		inner.Type = nil // drop T
		*eltPtr = inner  // drop &
	}
}

// addressedLiteral returns the composite literal of an expression of the
// form &T{...}, or nil.
func addressedLiteral(expr ast.Expr) *ast.CompositeLit {
	addr, ok := expr.(*ast.UnaryExpr)
	if !ok || addr.Op != token.AND {
		return nil
	}

	inner, _ := addr.X.(*ast.CompositeLit)

	return inner
}

func isBlank(expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)

	return ok && ident.Name == "_"
}

func simplify(file *ast.File) {
	// remove empty declarations such as "const ()", etc
	removeEmptyDeclGroups(file)

	var s simplifier

	ast.Walk(s, file)
}

func removeEmptyDeclGroups(file *ast.File) {
	kept := 0

	for _, decl := range file.Decls {
		if gen, ok := decl.(*ast.GenDecl); !ok || !isEmpty(file, gen) {
			file.Decls[kept] = decl
			kept++
		}
	}

	file.Decls = file.Decls[:kept]
}

func isEmpty(file *ast.File, gen *ast.GenDecl) bool {
	if gen.Doc != nil || gen.Specs != nil {
		return false
	}

	for _, c := range file.Comments {
		// if there is a comment in the declaration, it is not considered empty
		if gen.Pos() <= c.Pos() && c.End() <= gen.End() {
			return false
		}
	}

	return true
}

// match reports whether pattern == val (structurally, ignoring positions).
// It is the wildcard-free variant of match in cmd/gofmt/rewrite.go.
func match(pattern, val reflect.Value) bool {
	if decided, result := matchShallow(pattern, val); decided {
		return result
	}

	pat := reflect.Indirect(pattern)
	value := reflect.Indirect(val)

	if decided, result := matchValidity(pat, value); decided {
		return result
	}

	return matchDeep(pat, value)
}

// matchValidity decides the comparison if at least one value is invalid.
// The first result reports whether the comparison is decided.
func matchValidity(pattern, val reflect.Value) (bool, bool) {
	if !pattern.IsValid() || !val.IsValid() {
		return true, !pattern.IsValid() && !val.IsValid()
	}

	return false, false
}

// matchShallow decides the comparison without descending into the values,
// if possible. The first result reports whether the comparison is decided.
func matchShallow(pattern, val reflect.Value) (bool, bool) {
	if decided, result := matchValidity(pattern, val); decided {
		return true, result
	}

	if pattern.Type() != val.Type() {
		return true, false
	}

	return matchSpecial(pattern, val)
}

// matchDeep compares two valid, dereferenced values of the same type.
func matchDeep(pat, value reflect.Value) bool {
	switch pat.Kind() { //nolint:exhaustive // all other kinds are compared by value below
	case reflect.Slice:
		return pat.Len() == value.Len() &&
			matchAll(pat.Len(), func(i int) bool { return match(pat.Index(i), value.Index(i)) })
	case reflect.Struct:
		return matchAll(pat.NumField(), func(i int) bool { return match(pat.Field(i), value.Field(i)) })
	case reflect.Interface:
		return match(pat.Elem(), value.Elem())
	}

	// Handle token integers, etc.
	return pat.Interface() == value.Interface()
}

// matchAll reports whether f(i) holds for all i in [0, n).
func matchAll(n int, f func(i int) bool) bool {
	for i := range n {
		if !f(i) {
			return false
		}
	}

	return true
}

// matchSpecial handles the types that are not compared field by field. The
// first result reports whether the comparison is decided. Object pointers
// (*ast.Object) need no special case, as files are parsed with
// SkipObjectResolution and Ident is compared by name only.
func matchSpecial(pattern, val reflect.Value) (bool, bool) {
	if !pattern.CanInterface() || !val.CanInterface() {
		return false, false
	}

	switch pat := pattern.Interface().(type) {
	case *ast.Ident:
		// For identifiers, only the names need to match.
		value, _ := reflect.TypeAssert[*ast.Ident](val)

		return true, sameIdent(pat, value)
	case token.Pos:
		// token positions always match
		return true, true
	case *ast.CallExpr:
		// For calls, the Ellipsis fields (token.Pos) must
		// match since that is how f(x) and f(x...) are different.
		// Otherwise the remaining fields are compared.
		value, _ := reflect.TypeAssert[*ast.CallExpr](val)

		return differentEllipsis(pat, value), false
	}

	return false, false
}

// sameIdent reports whether both identifiers are nil or have the same name.
func sameIdent(pat, value *ast.Ident) bool {
	if pat == nil || value == nil {
		return pat == value
	}

	return pat.Name == value.Name
}

// differentEllipsis reports whether exactly one of the calls has an
// ellipsis (f(x) vs. f(x...)).
func differentEllipsis(pat, value *ast.CallExpr) bool {
	return pat != nil && value != nil && pat.Ellipsis.IsValid() != value.Ellipsis.IsValid()
}
