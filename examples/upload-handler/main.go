package main

import (
	"errors"
	"log"
	"net/http"
	"os"

	shrinkee "github.com/kodee-systems/shrinkee-go"
)

func main() {
	client, err := shrinkee.New(os.Getenv("SHRINKEE_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/upload", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 51<<20) // 50 MiB image plus the form around it
		file, _, err := r.FormFile("image")
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "The image is larger than 50 MiB", http.StatusRequestEntityTooLarge)
			return
		}
		if err != nil {
			http.Error(w, "Send an image in the field 'image'", http.StatusBadRequest)
			return
		}
		defer file.Close()

		result, err := client.Optimize(r.Context(), shrinkee.File{Reader: file}, shrinkee.ProcessOptions{Format: "webp"})
		if err != nil {
			log.Println(err)
			status := http.StatusBadGateway
			var apiErr *shrinkee.APIError
			if errors.As(err, &apiErr) && (apiErr.Status == 413 || apiErr.Status == 422) {
				status = apiErr.Status
			}
			http.Error(w, "The image could not be processed", status)
			return
		}
		w.Header().Set("Content-Type", result.ContentType)
		w.Write(result.Data)
	})

	log.Fatal(http.ListenAndServe(":3000", nil))
}
