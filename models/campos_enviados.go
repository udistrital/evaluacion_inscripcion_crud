package models

import (
	"encoding/json"
	"strings"

	"github.com/astaxie/beego/orm"
)

// CamposEnviados registra cuáles de los campos opcionales vinieron en el cuerpo
// de una petición PUT. La clave es el nombre del campo del modelo y el valor es
// true cuando la clave llegó con valor JSON null.
//
// Un struct de Go no distingue entre "clave ausente" y "clave en null": ambas
// dejan el valor cero. Por eso la presencia se lee del cuerpo crudo:
//   - ausente:       el campo no se toca.
//   - presente null: la columna se pone en NULL de forma deliberada.
//   - presente con valor: la columna se actualiza con ese valor.
type CamposEnviados map[string]bool

// CamposDelCuerpo recorre el cuerpo JSON y devuelve cuáles de los campos dados
// están presentes. La comparación de nombres ignora mayúsculas, igual que
// json.Unmarshal al llenar el modelo. Si el cuerpo no es un objeto JSON
// devuelve un conjunto vacío.
func CamposDelCuerpo(cuerpo []byte, campos ...string) CamposEnviados {
	enviados := CamposEnviados{}
	var crudo map[string]json.RawMessage
	if err := json.Unmarshal(cuerpo, &crudo); err != nil {
		return enviados
	}
	for clave, valor := range crudo {
		for _, campo := range campos {
			if strings.EqualFold(clave, campo) {
				enviados[campo] = strings.TrimSpace(string(valor)) == "null"
			}
		}
	}
	return enviados
}

// valorOpcional agrega a params el campo indicado si vino en el cuerpo: nil
// (NULL en base) cuando llegó en null, o el valor ya decodificado en el modelo.
func (e CamposEnviados) valorOpcional(params orm.Params, campo string, valor interface{}) {
	esNulo, enviado := e[campo]
	if !enviado {
		return
	}
	if esNulo {
		params[campo] = nil
		return
	}
	params[campo] = valor
}

// actualizarCamposOpcionales escribe solo las columnas de params sobre el
// registro indicado. No hace nada si params está vacío.
func actualizarCamposOpcionales(o orm.Ormer, modelo interface{}, id int, params orm.Params) error {
	if len(params) == 0 {
		return nil
	}
	_, err := o.QueryTable(modelo).Filter("Id", id).Update(params)
	return err
}

// actualizarConCamposOpcionales ejecuta la actualización base y, si hay campos
// opcionales presentes, los escribe en la misma transacción. Sin campos
// opcionales conserva el comportamiento original: un solo UPDATE sin
// transacción explícita.
func actualizarConCamposOpcionales(o orm.Ormer, modelo interface{}, id int, params orm.Params, base func() error) (err error) {
	if len(params) == 0 {
		return base()
	}
	if err = o.Begin(); err != nil {
		return err
	}
	if err = base(); err == nil {
		err = actualizarCamposOpcionales(o, modelo, id, params)
	}
	if err != nil {
		_ = o.Rollback()
		return err
	}
	return o.Commit()
}
