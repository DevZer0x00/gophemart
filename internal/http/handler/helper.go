package handler

import (
	"net/http"

	"github.com/rs/zerolog"
)

func InternalError(w http.ResponseWriter, logger *zerolog.Logger, msg string, err error) {
	logger.
		Error().
		Err(err).
		Msg(msg)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

func PaymentRequired(w http.ResponseWriter) {
	http.Error(w, http.StatusText(http.StatusPaymentRequired), http.StatusPaymentRequired)
}

func ValidationError(w http.ResponseWriter) {
	http.Error(w, http.StatusText(http.StatusUnprocessableEntity), http.StatusUnprocessableEntity)
}

func NoContent(w http.ResponseWriter) {
	http.Error(w, http.StatusText(http.StatusNoContent), http.StatusNoContent)
}

func BadRequest(w http.ResponseWriter) {
	http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
}

func NotAuthorized(w http.ResponseWriter) {
	http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
}

func AlreadyExists(w http.ResponseWriter) {
	http.Error(w, http.StatusText(http.StatusConflict), http.StatusConflict)
}

func WithAuthToken(w http.ResponseWriter, signedToken string) {
	w.Header().Add("Authorization", "Bearer "+signedToken)
}
