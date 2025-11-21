package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthCheck(t *testing.T) {
	// Creamos una petición HTTP simulada
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	// Creamos un ResponseRecorder para capturar la respuesta
	rr := httptest.NewRecorder()

	// Ejecutamos el handler
	HealthCheck(rr, req)

	// Validamos el código de estado
	if rr.Code != http.StatusOK {
		t.Errorf("esperado estado %d, obtenido %d", http.StatusOK, rr.Code)
	}

	// Validamos el content-type
	contentType := rr.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("esperado Content-Type application/json, obtenido %s", contentType)
	}

	// Validamos el cuerpo JSON
	var body map[string]string
	err := json.Unmarshal(rr.Body.Bytes(), &body)
	if err != nil {
		t.Errorf("error al parsear JSON: %v", err)
	}

	if body["status"] != "ok" {
		t.Errorf("esperado status 'ok', obtenido %s", body["status"])
	}

	if body["message"] != "service running" {
		t.Errorf("esperado message 'service running', obtenido %s", body["message"])
	}
}
