package SQLite

import (
	"context"
	"database/sql"
	"goapi/internal/api/repository/DAL"
	"goapi/internal/api/repository/models"
)

type DeviceRepository struct {
	sqlDB *sql.DB
	createStmt,
	readStmt,
	readManyStmt,
	updateStmt,
	deleteStmt *sql.Stmt
	ctx context.Context
}

func NewDeviceRepository(sqlDB DAL.SQLDatabase, ctx context.Context) (models.DeviceRepository, error) {

	repo := &DeviceRepository{
		sqlDB: sqlDB.Connection(),
		ctx:   ctx,
	}
	
	if _, err := repo.sqlDB.Exec(`CREATE TABLE IF NOT EXISTS device (
		id VARCHAR(6) PRIMARY KEY,
		description TEXT,
		created_at TIMESTAMP
	);`); err != nil {
		repo.sqlDB.Close()
		return nil, err
	}

	// * Create needed Prepared SQL statements, this is more efficient than running each query individually
	createStmt, err := repo.sqlDB.Prepare(`INSERT INTO device (id, description, created_at) VALUES (?, ?, ?)`)
	if err != nil {
		repo.sqlDB.Close() // Close the database connection if statement preparation fails
		return nil, err
	}
	repo.createStmt = createStmt

	readStmt, err := repo.sqlDB.Prepare("SELECT * FROM device WHERE id = ?")
	if err != nil {
		repo.sqlDB.Close()
		return nil, err
	}
	repo.readStmt = readStmt

	readManyStmt, err := repo.sqlDB.Prepare("SELECT * FROM device LIMIT ? OFFSET ?")
	if err != nil {
		repo.sqlDB.Close()
		return nil, err
	}
	repo.readManyStmt = readManyStmt

	updateStmt, err := repo.sqlDB.Prepare("UPDATE device SET id = ?, description = ?, created_at = ? WHERE id = ?")
	if err != nil {
		repo.sqlDB.Close()
		return nil, err
	}
	repo.updateStmt = updateStmt

	deleteStmt, err := repo.sqlDB.Prepare("DELETE FROM device WHERE id = ?")
	if err != nil {
		repo.sqlDB.Close()
		return nil, err
	}
	repo.deleteStmt = deleteStmt

	go repo.Close(ctx)

	return repo, nil
}

func (r *DeviceRepository) Close(ctx context.Context) {

	<-ctx.Done()
	r.createStmt.Close()
	r.readStmt.Close()
	r.updateStmt.Close()
	r.deleteStmt.Close()
	r.readManyStmt.Close()
	r.sqlDB.Close()
}

func (r *DeviceRepository) Create(device *models.Device, ctx context.Context) error {

	_, err := r.createStmt.ExecContext(ctx, device.ID, device.Description, device.CreatedAt)
	if err != nil {
		return err
	}
	return nil
}

func (r *DeviceRepository) ReadOne(id string, ctx context.Context) (*models.Device, error) {
	row := r.readStmt.QueryRowContext(ctx, id)
	var device models.Device
	err := row.Scan(&device.ID, &device.Description, &device.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &device, nil
}

func (r *DeviceRepository) ReadMany(page int, rowsPerPage int, ctx context.Context) ([]*models.Device, error) {

	if page < 1 {
		return r.ReadAll()
	}

	offset := rowsPerPage * (page - 1)
	rows, err := r.readManyStmt.QueryContext(ctx, rowsPerPage, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var devices []*models.Device
	for rows.Next() {
		var d models.Device
		err := rows.Scan(&d.ID, &d.Description, &d.CreatedAt)
		if err != nil {
			return nil, err
		}
		devices = append(devices, &d)
	}
	return devices, nil
}

func (r *DeviceRepository) ReadAll() ([]*models.Device, error) {
	rows, err := r.sqlDB.QueryContext(context.Background(), "SELECT * FROM device")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var devices []*models.Device
	for rows.Next() {
		var d models.Device
		err := rows.Scan(&d.ID, &d.Description, &d.CreatedAt)
		if err != nil {
			return nil, err
		}
		devices = append(devices, &d)
	}
	return devices, nil
}

func (r *DeviceRepository) Update(device *models.Device, ctx context.Context) (int64, error) {
	res, err := r.updateStmt.ExecContext(ctx, device.ID, device.Description, device.CreatedAt, device.ID)
	if err != nil {
		return 0, err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	return rowsAffected, nil
}

func (r *DeviceRepository) Delete(device *models.Device, ctx context.Context) (int64, error) {
	res, err := r.deleteStmt.ExecContext(ctx, device.ID)
	if err != nil {
		return 0, err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	return rowsAffected, nil
}
