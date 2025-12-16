package responses

import "practicaPrueba/internal/domain"

func DefaultResponse() domain.GenericResponse {
	return domain.GenericResponse{
		Message: "Servicio funcionando correctamente",
		Data: map[string]string{
			"status": "ok",
		},
	}
}
