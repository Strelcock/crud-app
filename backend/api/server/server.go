package server

import (
	"autocrud/internal/domain/parts"
	"autocrud/pkg/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// type Router struct {
// 	srv IPartsService
// }

func Listen(r *chi.Mux, srv IPartsService) {
	r.Get("/parts", func(w http.ResponseWriter, r *http.Request) {
		parts := srv.GetAll()
		err := json.WriteResponse(w, parts, http.StatusOK)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}

	})

	r.Get("/part/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		part, err := srv.FindById(id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		log.Println("server: ", part)

		log.Printf("GET: Image len %d bytes\n", len(part.Image))
		err = json.WriteResponse(w, part, http.StatusOK)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

	})

	r.Post("/part", func(w http.ResponseWriter, r *http.Request) {
		rq, err := json.ParseRequest[CreateRequest](r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		log.Printf("POST: Image len %d bytes\n", len(rq.Image))
		part := parts.New(rq.Id, rq.Name, rq.Image)
		err = srv.Create(part)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		err = json.WriteResponse(w, "Created", http.StatusCreated)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	r.Delete("/part/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		err := srv.Delete(id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		err = json.WriteResponse(w, "Deleted", http.StatusOK)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	r.Put("/part", func(w http.ResponseWriter, r *http.Request) {
		rq, err := json.ParseRequest[CreateRequest](r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		part := parts.New(rq.Id, rq.Name, rq.Image)

		err = srv.Update(part)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	log.Println("Server is listening on :8080")
	http.ListenAndServe(":8080", r)
}
