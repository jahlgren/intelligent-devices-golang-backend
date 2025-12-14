package service

import (
	"context"
	"goapi/internal/api/repository/DAL"
	"goapi/internal/api/repository/DAL/SQLite"
	device "goapi/internal/api/service/device"
	reading "goapi/internal/api/service/reading"
	"log"
)

type DeviceServiceType int
type ReadingServiceType int

const (
	SQLiteDeviceService DeviceServiceType = iota
)

const (
	SQLiteReadingService ReadingServiceType = iota
)

type ServiceFactory struct {
	db     DAL.SQLDatabase
	logger *log.Logger
	ctx    context.Context
}

// * Factory for creating data service *
func NewServiceFactory(db DAL.SQLDatabase, logger *log.Logger, ctx context.Context) *ServiceFactory {
	return &ServiceFactory{
		db:     db,
		logger: logger,
		ctx:    ctx,
	}
}

func (sf *ServiceFactory) CreateDeviceService(serviceType DeviceServiceType) (*device.DeviceServiceSQLite, error) {

	switch serviceType {

	case SQLiteDeviceService:
		repo, err := SQLite.NewDeviceRepository(sf.db, sf.ctx)
		if err != nil {
			return nil, err
		}
		ds := device.NewDeviceServiceSQLite(repo)
		return ds, nil
	default:
		return nil, device.DeviceError{Message: "Invalid device service type."}
	}
}

func (sf *ServiceFactory) CreateReadingService(serviceType ReadingServiceType) (*reading.ReadingServiceSQLite, error) {

	switch serviceType {

	case SQLiteReadingService:
		repo, err := SQLite.NewReadingRepository(sf.db, sf.ctx)
		if err != nil {
			return nil, err
		}
		ds := reading.NewReadingServiceSQLite(repo)
		return ds, nil
	default:
		return nil, reading.ReadingError{Message: "Invalid reading service type."}
	}
}