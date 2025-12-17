package responses

import "practicaPrueba/internal/domain"

func PostResponse(request domain.PostRequest) domain.PostResponse {
	return domain.PostResponse{
		Message: "Hola " + request.Name + " " + request.Lastname + " esta es una API  de prueba",
		Email:   request.Email,
	}
}
