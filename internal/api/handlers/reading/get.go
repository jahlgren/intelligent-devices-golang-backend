package reading

import (
	"context"
	"encoding/json"
	service "goapi/internal/api/service/reading"
	"log"
	"net/http"
	"time"
)

// * The GET method retrieves all resources identified by a URI *
// * curl -X GET http://127.0.0.1:8080/devices -i -u admin:password -H "Content-Type: application/json"
func GetHandler(w http.ResponseWriter, r *http.Request, logger *log.Logger, ds service.ReadingService) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	
	deviceId := r.PathValue("id")

	readings, err := ds.ReadAllByDeviceId(deviceId, ctx)
	if err != nil {
		logger.Println("Could not get readings:", err, readings)
		http.Error(w, "Internal Server error.", http.StatusInternalServerError)
		return
	}
	if len(readings) == 0 {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error": "Resource not found."}`))
		return
	}

	// * Return the data to the user as JSON with a 200 OK status code
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(readings); err != nil {
		logger.Println("Error encoding readings:", err, readings)
		http.Error(w, "Internal Server error.", http.StatusInternalServerError)
		return
	}
}
