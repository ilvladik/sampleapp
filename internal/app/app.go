package app

import (
	"net/http"

	"github.com/ilvladik/sampleapp/internal/app/handlers"
	"github.com/ilvladik/sampleapp/internal/app/middlewares"
	"github.com/ilvladik/sampleapp/utils"
)

func Run() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.Default)
	mux.HandleFunc("/ping", handlers.Ping)
	mux.HandleFunc("/fail", handlers.Fail)

	handler := middlewares.WithRequestID(mux)

	utils.LogInfo("Server is starting on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		utils.LogError("server error: " + err.Error())
	}
}
