package main

import (
	"errors"
	"fmt"
	"strings"
)

// Estado Variable
type Estado string

// Constantes de Estado
const (
	Pendiente Estado = "Pendiente"
	Enviado   Estado = "Enviado"
	Fallido   Estado = "Fallido"
)

// Correo Tipo correo
type Correo struct {
	Destinatario string
	Asunto       string
	Cuerpo       string
	Estado       Estado
}

// Validación
func validarCorreo(c Correo) error {
	if strings.TrimSpace(c.Destinatario) == "" {
		return errors.New("el destinatario está vacío")

	}
	if strings.TrimSpace(c.Asunto) == "" {
		return errors.New("el asunto está vacío")

	}
	if strings.TrimSpace(c.Cuerpo) == "" {
		return errors.New("el cuerpo está vacío")
	}
	return nil
}

func (c *Correo) enviarCorreo() {
	if err := validarCorreo(*c); err != nil {
		c.Estado = Fallido
		fmt.Println("Error:", err)
	} else {
		c.Estado = Enviado
	}
}

// Estadísticas
func mostrarEstadisticas(correos []Correo) {
	enviados := float64(0)
	fallidos := float64(0)
	total := float64(len(correos))

	for _, c := range correos {
		if c.Estado == Enviado {
			enviados++
		} else if c.Estado == Fallido {
			fallidos++
		}

	}
	porcentaje_enviados := float64(0)
	porcentaje_fallidos := float64(0)

	if total != 0 {
		porcentaje_enviados = (enviados / total) * 100
		porcentaje_fallidos = (fallidos / total) * 100
	}
	fmt.Println("Total:", len(correos))
	fmt.Println("Estados:", enviados)
	fmt.Println("Fallidos:", fallidos)
	fmt.Println("Porcentaje Enviados:", porcentaje_enviados)
	fmt.Println("Porcentaje Fallidos:", porcentaje_fallidos)

}
func main() {
	correos := []Correo{
		{
			Destinatario: "alumno1@example.com",
			Asunto:       "Prueba1",
			Cuerpo:       "Cuerpo de mi correo",
			Estado:       Pendiente,
		},
		{
			Destinatario: "alumno2@example.com",
			Asunto:       "Prueba2",
			Cuerpo:       "Cuerpo de mi correo",
			Estado:       Pendiente,
		},
		{
			Destinatario: "",
			Asunto:       "Prueba3",
			Cuerpo:       "Cuerpo de mi correo",
			Estado:       Pendiente,
		},
	}

	for i := range correos {
		correos[i].enviarCorreo()
		fmt.Println(correos[i].Destinatario, correos[i].Estado)
	}

	mostrarEstadisticas(correos)
}
