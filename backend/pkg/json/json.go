package json

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

func ParseRequest[T any](src io.ReadCloser) (*T, error) {
	var res T
	err := json.NewDecoder(src).Decode(&res)

	log.Println(res)
	if err != nil {
		return nil, err
	}

	return &res, nil

}

func WriteResponse(w http.ResponseWriter, data any, code int) error {
	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	w.WriteHeader(code)
	w.Write(bytes)
	return nil
}
