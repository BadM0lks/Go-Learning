package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestValidarCorreo(t *testing.T) {
	casos := []struct {
		nombre        string
		correo        Correo
		errorEsperado string
	}{
		{"válido", Correo{Destinatario: "prueba@example.com", Asunto: "Asunto", Cuerpo: "Mensaje"}, ""},
		{"destinatario vacío", Correo{Destinatario: " \t ", Asunto: "Asunto", Cuerpo: "Mensaje"}, "el destinatario está vacío"},
		{"asunto vacío", Correo{Destinatario: "prueba@example.com", Asunto: "   ", Cuerpo: "Mensaje"}, "el asunto está vacío"},
		{"cuerpo vacío", Correo{Destinatario: "prueba@example.com", Asunto: "Asunto", Cuerpo: "\n"}, "el cuerpo está vacío"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			err := validarCorreo(caso.correo)
			if caso.errorEsperado == "" {
				if err != nil {
					t.Fatalf("error inesperado: %v", err)
				}
				return
			}
			if err == nil || err.Error() != caso.errorEsperado {
				t.Fatalf("error obtenido: %v; esperado: %s", err, caso.errorEsperado)
			}
		})
	}
}

func TestEnviarCorreoCambiaElEstadoOriginal(t *testing.T) {
	casos := []struct {
		nombre   string
		correo   Correo
		esperado Estado
	}{
		{"válido", Correo{Destinatario: "prueba@example.com", Asunto: "Asunto", Cuerpo: "Mensaje", Estado: Pendiente}, Enviado},
		{"inválido", Correo{Destinatario: "", Asunto: "Asunto", Cuerpo: "Mensaje", Estado: Pendiente}, Fallido},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			c := caso.correo
			capturarSalida(t, func() { c.enviarCorreo() })
			if c.Estado != caso.esperado {
				t.Fatalf("estado obtenido: %s; esperado: %s", c.Estado, caso.esperado)
			}
		})
	}
}

func TestMostrarEstadisticas(t *testing.T) {
	casos := []struct {
		nombre   string
		correos  []Correo
		esperado []string
	}{
		{"dos enviados y un fallido", []Correo{{Estado: Enviado}, {Estado: Enviado}, {Estado: Fallido}}, []string{"Total: 3", "Estados: 2", "Fallidos: 1", "Porcentaje Enviados: 66.66666666666666", "Porcentaje Fallidos: 33.33333333333333"}},
		{"sin correos", nil, []string{"Total: 0", "Porcentaje Enviados: 0", "Porcentaje Fallidos: 0"}},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			salida := capturarSalida(t, func() { mostrarEstadisticas(caso.correos) })
			for _, esperado := range caso.esperado {
				if !strings.Contains(salida, esperado) {
					t.Fatalf("no se encontró %q en %q", esperado, salida)
				}
			}
			if strings.Contains(salida, "NaN") {
				t.Fatalf("la salida contiene NaN: %s", salida)
			}
		})
	}
}

func capturarSalida(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	anterior := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = anterior }()
	f()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	salida, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	r.Close()
	return string(salida)
}
