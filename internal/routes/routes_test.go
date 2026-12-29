package routes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, root, rel, text string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func summary(rs []Route) string {
	var lines []string
	for _, r := range rs {
		lines = append(lines, r.Group+" "+r.Method+" "+r.Path+" ["+strings.Join(r.Checks, ",")+"]")
	}
	return strings.Join(lines, "\n")
}

func TestExpress(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "package.json", "{}")
	write(t, dir, "src/index.ts", `import router from './router/index';
const app = express();
app.use('/api', router);
// app.get('/commented', x)
`)
	write(t, dir, "src/router/index.ts", `import { Router } from "express";
import userRoute from "../services/users/route";
const router = Router();
router.use("/users", userRoute);
export default router;
`)
	write(t, dir, "src/services/users/route.ts", `import { Router } from 'express';
import photos from '../photos/router';
const router = Router();
router.post('/login', login);
router.get(
  '/profile',
  authenticate,
  getProfile,
);
router.use(authenticate);
router.put('/:id', upload.single('photo'), update);
router.use('/:id/photos', photos);
export default router;
`)
	// a nested router that reads the parent's params
	write(t, dir, "src/services/photos/router.ts", `const router = Router({ mergeParams: true });
router.post('/', create);
export default router;
`)
	rs, kind, err := Extract(dir)
	if err != nil || kind != "express" {
		t.Fatal(kind, err)
	}
	want := "users POST /api/users/login []\nusers GET /api/users/profile [login]\nusers PUT /api/users/{id} [login]\nusers POST /api/users/{id}/photos [login]"
	if got := summary(rs); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestGin(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "go.mod", "module x\n")
	write(t, dir, "internal/router/router.go", `package router
func Register(r *gin.Engine) {
	api := r.Group("/api")
	skills := api.Group("/skills")
	store.RegisterRoutes(skills, nil)
	keys.RegisterRoutes(api.Group("/api-keys"), nil)
	svc := newImages(r, api)
	_ = svc
	proxy.RegisterRoutes(r, nil)
}
func newImages(r *gin.Engine, api *gin.RouterGroup) int {
	images.RegisterRoutes(r, api, nil)
	return 0
}
`)
	write(t, dir, "internal/services/store/route.go", `package store
func RegisterRoutes(rg *gin.RouterGroup, h *Controller) {
	rg.GET("", h.List)
	rg.DELETE("/:name", userctx.Require(), h.Delete)
}
`)
	write(t, dir, "internal/services/keys/route.go", `package keys
func RegisterRoutes(rg *gin.RouterGroup, h *Controller) {
	rg.Use(userctx.Require(), loginOnly)
	rg.GET("", h.List)
}
`)
	write(t, dir, "internal/services/images/route.go", `package images
func RegisterRoutes(r *gin.Engine, api *gin.RouterGroup, h *Controller) {
	r.GET("/images/:file", h.Serve)
	user := userctx.Require()
	admin := userctx.RequireAdmin()
	g := api.Group("/images", user)
	g.POST("/:id", admin, uuidparam.Require("id"), h.Get)
}
`)
	write(t, dir, "internal/services/proxy/route.go", `package proxy
func RegisterRoutes(r *gin.Engine, h *Controller) {
	r.Any("/v1/*path", h.Handle)
}
`)
	rs, kind, err := Extract(dir)
	if err != nil || kind != "gin" {
		t.Fatal(kind, err)
	}
	want := strings.Join([]string{
		"api-keys GET /api/api-keys [user,login-token]",
		"images POST /api/images/{id} [user,admin]",
		"images GET /images/{file} []",
		"skills GET /api/skills []",
		"skills DELETE /api/skills/{name} [user]",
		"v1 ANY /v1/{*path} []",
	}, "\n")
	if got := summary(rs); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
