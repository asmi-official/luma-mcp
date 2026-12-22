package routes

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Gin reads a Gin app with the Go parser. It starts at the function in package
// router that receives the *gin.Engine (Register), follows groups (x.Group(path,
// mw...)), x.Use(mw...) in order, calls to helper functions in the same package,
// and calls to <pkg>.RegisterRoutes(...) in other packages of the module, binding
// their parameters to the groups passed in.
func Gin(dir string) ([]Route, error) {
	g := &ginReader{fset: token.NewFileSet(), funcs: map[string]map[string]*ast.FuncDecl{}}
	if err := g.parse(dir); err != nil {
		return nil, err
	}
	entry := g.funcs["router"]["Register"]
	if entry == nil {
		return nil, nil
	}
	root := map[string]*group{}
	if len(entry.Type.Params.List) > 0 && len(entry.Type.Params.List[0].Names) > 0 {
		root[entry.Type.Params.List[0].Names[0].Name] = &group{checks: []string{}}
	}
	g.eval("router", entry, root, 0)
	sortRoutes(g.out)
	return g.out, nil
}

type group struct {
	prefix string
	checks []string
}

type ginReader struct {
	fset  *token.FileSet
	funcs map[string]map[string]*ast.FuncDecl // package name -> func name -> decl
	out   []Route
}

func (g *ginReader) parse(dir string) error {
	return filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() && (name == "vendor" || name == "node_modules" || strings.HasPrefix(name, ".")) && path != dir {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(g.fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil // a file that does not parse is not a route file we can read
		}
		pkg := f.Name.Name
		if g.funcs[pkg] == nil {
			g.funcs[pkg] = map[string]*ast.FuncDecl{}
		}
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Body != nil {
				// RegisterRoutes exists in many packages; keep each under its package
				g.funcs[pkg][fn.Name.Name] = fn
			}
		}
		return nil
	})
}

// ginChecks names what a middleware checks; others (parameter validation) are not access checks.
var ginChecks = map[string]string{
	"userctx.Require":      "user",
	"userctx.RequireAdmin": "admin",
	"loginOnly":            "login-token",
}

func (g *ginReader) eval(pkg string, fn *ast.FuncDecl, vars map[string]*group, depth int) {
	if depth > 8 {
		return
	}
	// middleware held in local variables: user := userctx.Require()
	mws := map[string]string{}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.AssignStmt:
			if len(s.Lhs) != 1 || len(s.Rhs) != 1 {
				return true
			}
			name, ok := s.Lhs[0].(*ast.Ident)
			if !ok {
				return true
			}
			call, ok := s.Rhs[0].(*ast.CallExpr)
			if !ok {
				return true
			}
			if grp := g.groupOf(call, vars, mws); grp != nil {
				vars[name.Name] = grp
			} else {
				mws[name.Name] = exprName(call.Fun)
				// x := helper(r, api, ...) may register routes too
				g.call(pkg, call, vars, mws, depth)
			}
		case *ast.ExprStmt:
			call, ok := s.X.(*ast.CallExpr)
			if ok {
				g.call(pkg, call, vars, mws, depth)
			}
		}
		return true
	})
}

// groupOf: x.Group(path, mw...) on a known group.
func (g *ginReader) groupOf(call *ast.CallExpr, vars map[string]*group, mws map[string]string) *group {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Group" || len(call.Args) == 0 {
		return nil
	}
	parent := g.resolve(sel.X, vars, mws)
	path, ok := stringLit(call.Args[0])
	if parent == nil || !ok {
		return nil
	}
	return &group{prefix: normalize(parent.prefix, path), checks: middlewareChecks(call.Args[1:], parent.checks, mws)}
}

// resolve: an identifier bound to a group, or an inline x.Group(...).
func (g *ginReader) resolve(e ast.Expr, vars map[string]*group, mws map[string]string) *group {
	switch x := e.(type) {
	case *ast.Ident:
		return vars[x.Name]
	case *ast.CallExpr:
		return g.groupOf(x, vars, mws)
	}
	return nil
}

var ginMethods = map[string]string{"GET": "GET", "POST": "POST", "PUT": "PUT", "PATCH": "PATCH", "DELETE": "DELETE", "Any": "ANY", "HEAD": "HEAD", "OPTIONS": "OPTIONS"}

func (g *ginReader) call(pkg string, call *ast.CallExpr, vars map[string]*group, mws map[string]string, depth int) {
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		// a route or Use on a group
		if grp := g.resolve(fun.X, vars, mws); grp != nil {
			if fun.Sel.Name == "Use" {
				grp.checks = middlewareChecks(call.Args, grp.checks, mws)
				return
			}
			if method, ok := ginMethods[fun.Sel.Name]; ok && len(call.Args) >= 2 {
				if path, ok := stringLit(call.Args[0]); ok {
					full := normalize(grp.prefix, path)
					g.out = append(g.out, Route{Method: method, Path: full, Group: groupOf(full),
						Checks: middlewareChecks(call.Args[1:len(call.Args)-1], grp.checks, mws)})
				}
			}
			return
		}
		// <pkg>.Func(args) in another package of the module
		if p, ok := fun.X.(*ast.Ident); ok {
			if target := g.funcs[p.Name][fun.Sel.Name]; target != nil {
				g.evalWith(p.Name, target, call.Args, vars, mws, depth)
			}
		}
	case *ast.Ident:
		// a helper function in the same package
		if target := g.funcs[pkg][fun.Name]; target != nil {
			g.evalWith(pkg, target, call.Args, vars, mws, depth)
		}
	}
	// arguments may themselves be calls building routes (rare); nested calls are
	// visited by ast.Inspect in eval
}

// evalWith evaluates fn with its parameters bound to the groups passed as args.
func (g *ginReader) evalWith(pkg string, fn *ast.FuncDecl, args []ast.Expr, vars map[string]*group, mws map[string]string, depth int) {
	bound := map[string]*group{}
	i := 0
	for _, field := range fn.Type.Params.List {
		for _, name := range field.Names {
			if i < len(args) {
				if grp := g.resolve(args[i], vars, mws); grp != nil {
					bound[name.Name] = &group{prefix: grp.prefix, checks: grp.checks}
				}
			}
			i++
		}
	}
	if len(bound) == 0 {
		return
	}
	g.eval(pkg, fn, bound, depth+1)
}

func middlewareChecks(args []ast.Expr, checks []string, mws map[string]string) []string {
	out := append([]string{}, checks...)
	for _, a := range args {
		name := exprName(a)
		if call, ok := a.(*ast.CallExpr); ok {
			name = exprName(call.Fun)
		}
		if alias, ok := mws[name]; ok {
			name = alias
		}
		out = addCheck(out, ginChecks[name])
	}
	return out
}

func exprName(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return exprName(x.X) + "." + x.Sel.Name
	case *ast.CallExpr:
		return exprName(x.Fun)
	}
	return ""
}

func stringLit(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}
