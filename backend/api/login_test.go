package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AlejandroGMota/Tech-Science-Blog/backend/internal/config"
	"github.com/AlejandroGMota/Tech-Science-Blog/backend/internal/middleware"
)

func login(h http.HandlerFunc, ip, user, pass string) int {
	body := `{"user":"` + user + `","pass":"` + pass + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/admin/login", strings.NewReader(body))
	req.Header.Set("X-Real-IP", ip)
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec.Code
}

func TestLoginRechazaContrasenaVacia(t *testing.T) {
	h := loginHandler(&config.Config{AdminUser: "admin", AdminPass: ""}, middleware.NewSessionStore(), nuevoLimiteLogin())
	if code := login(h, "1.1.1.1", "admin", ""); code != http.StatusUnauthorized {
		t.Fatalf("sin ADMIN_PASS el login dio %d, quería 401", code)
	}
}

func TestLoginCorrectoEIncorrecto(t *testing.T) {
	h := loginHandler(&config.Config{AdminUser: "admin", AdminPass: "secreto"}, middleware.NewSessionStore(), nuevoLimiteLogin())
	if code := login(h, "1.1.1.1", "admin", "otra"); code != http.StatusUnauthorized {
		t.Fatalf("contraseña mala dio %d", code)
	}
	if code := login(h, "1.1.1.1", "admin", "secreto"); code != http.StatusOK {
		t.Fatalf("contraseña buena dio %d", code)
	}
}

func TestLoginSeBloqueaTrasFallos(t *testing.T) {
	limite := nuevoLimiteLogin()
	h := loginHandler(&config.Config{AdminUser: "admin", AdminPass: "secreto"}, middleware.NewSessionStore(), limite)
	for i := 0; i < maxFallosLogin; i++ {
		login(h, "2.2.2.2", "admin", "mala")
	}
	if code := login(h, "2.2.2.2", "admin", "secreto"); code != http.StatusTooManyRequests {
		t.Fatalf("tras %d fallos dio %d, quería 429", maxFallosLogin, code)
	}
	// Otra IP no queda bloqueada
	if code := login(h, "3.3.3.3", "admin", "secreto"); code != http.StatusOK {
		t.Fatalf("otra IP dio %d", code)
	}
	// Pasada la ventana vuelve a dejar entrar
	ahora := time.Now().Add(ventanaLogin + time.Minute)
	limite.ahora = func() time.Time { return ahora }
	if code := login(h, "2.2.2.2", "admin", "secreto"); code != http.StatusOK {
		t.Fatalf("pasada la ventana dio %d", code)
	}
}
