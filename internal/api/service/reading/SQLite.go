package reading

import (
	"context"
	"goapi/internal/api/repository/models"
	"time"
	"database/sql"
	"fmt"
)

// * Implementation of ReadingService for SQLite database *
type ReadingServiceSQLite struct {
	repo models.ReadingRepository
}

func NewReadingServiceSQLite(repo models.ReadingRepository) *ReadingServiceSQLite {
	return &ReadingServiceSQLite{
		repo: repo,
	}
}

func (ds *ReadingServiceSQLite) Create(data *models.Reading, ctx context.Context) error {

	if err := ds.Validate(data); err != nil {
		return ReadingError{Message: "Invalid reading: " + err.Error()}
	}

	err := ds.repo.Create(data, ctx)
	if err == sql.ErrNoRows {
		msg := fmt.Errorf("device %s does not exist", data.DeviceID)
		return ReadingError{Message: msg.Error()} 
	}

	return err
}

func (ds *ReadingServiceSQLite) ReadAllByDeviceId(deviceId string, ctx context.Context) ([]*models.Reading, error) {
	return ds.repo.ReadAllByDeviceId(deviceId, ctx)
}

func (ds *ReadingServiceSQLite) Delete(data *models.Reading, ctx context.Context) (int64, error) {
	return ds.repo.Delete(data, ctx)
}

func (ds *ReadingServiceSQLite) Validate(data *models.Reading) error {
	var errMsg string
	if data.DeviceID == "" || len(data.DeviceID) > 6 {
		errMsg += "DeviceID is required and must be less than or equal to 6 characters. "
	}
	if data.Type == "" || len(data.Type) > 32 {
		errMsg += "Type is required and must be less than or equal to 32 characters. "
	}
	_, err := time.Parse("2006-01-02T15:04:05Z", data.CreatedAt)
	if err != nil {
		errMsg += "CreatedAt must be in the format: 2021-01-01T12:00:00Z. "
	}
	if errMsg != "" {
		return ReadingError{Message: errMsg}
	}
	return nil
}
