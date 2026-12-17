package models

import "testing"

func TestCamposDelCuerpo(t *testing.T) {
	casos := []struct {
		nombre   string
		cuerpo   string
		esperado CamposEnviados
	}{
		{"parcial sin los campos opcionales", `{"Nombre":"x","Activo":true}`, CamposEnviados{}},
		{"campo con valor", `{"ExamenEstado":true}`, CamposEnviados{"ExamenEstado": false}},
		{"campo en null", `{"Opcion":null}`, CamposEnviados{"Opcion": true}},
		{"mayúsculas distintas", `{"examenestado":false}`, CamposEnviados{"ExamenEstado": false}},
		{"cuerpo que no es objeto", `[1,2]`, CamposEnviados{}},
		{"cuerpo inválido", `{`, CamposEnviados{}},
	}
	for _, c := range casos {
		obtenido := CamposDelCuerpo([]byte(c.cuerpo), "ExamenEstado", "Opcion")
		if len(obtenido) != len(c.esperado) {
			t.Errorf("%s: obtenido %v, esperado %v", c.nombre, obtenido, c.esperado)
			continue
		}
		for k, v := range c.esperado {
			if got, ok := obtenido[k]; !ok || got != v {
				t.Errorf("%s: obtenido %v, esperado %v", c.nombre, obtenido, c.esperado)
			}
		}
	}
}
