package handler

import (
	"axel/models"
	service "axel/services"
	"encoding/json"
	"net/http"
)

var userService *service.SchoolService

func InitSchoolHandler() {
	userService = service.NewSchoolService()
}

func CreatSchoolHandler(w http.ResponseWriter, r *http.Request) {
	var school models.School

	err := json.NewDecoder(r.Body).Decode(&school)
	if err != nil {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	if err := userService.CreateSchool(&school); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(userService)
}
