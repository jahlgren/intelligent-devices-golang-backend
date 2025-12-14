package SQLite

import (
	"context"
	"database/sql"
	"goapi/internal/api/repository/DAL"
	"goapi/internal/api/repository/models"
)

type ReadingRepository struct {
	sqlDB *sql.DB
	createStmt,
	readStmt,
	deleteStmt *sql.Stmt
	ctx context.Context
}

func NewReadingRepository(sqlDB DAL.SQLDatabase, ctx context.Context) (models.ReadingRepository, error) {

	repo := &ReadingRepository{
		sqlDB: sqlDB.Connection(),
		ctx:   ctx,
	}
	
	if _, err := repo.sqlDB.Exec(`CREATE TABLE IF NOT EXISTS reading (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	device_id VARCHAR(6) NOT NULL,
	type VARCHAR(32) NOT NULL,
	value REAL NOT NULL,
	created_at TIMESTAMP NOT NULL,

	FOREIGN KEY (device_id)
		REFERENCES device(id)
		ON DELETE CASCADE
);`); err != nil {
		repo.sqlDB.Close()
		return nil, err
	}

	// * Create needed Prepared SQL statements, this is more efficient than running each query individually
	createStmt, err := repo.sqlDB.Prepare(`INSERT INTO reading (device_id, type, value, created_at) VALUES (?, ?, ?, ?)`)
	if err != nil {
		repo.sqlDB.Close() // Close the database connection if statement preparation fails
		return nil, err
	}
	repo.createStmt = createStmt

	readStmt, err := repo.sqlDB.Prepare("SELECT * FROM reading WHERE device_id = ?")
	if err != nil {
		repo.sqlDB.Close()
		return nil, err
	}
	repo.readStmt = readStmt

	deleteStmt, err := repo.sqlDB.Prepare("DELETE FROM reading WHERE id = ?")
	if err != nil {
		repo.sqlDB.Close()
		return nil, err
	}
	repo.deleteStmt = deleteStmt

	go repo.Close(ctx)

	return repo, nil
}

func (r *ReadingRepository) Close(ctx context.Context) {

	<-ctx.Done()
	r.createStmt.Close()
	r.deleteStmt.Close()
	r.sqlDB.Close()
}

func (r *ReadingRepository) Create(data *models.Reading, ctx context.Context) error {

	// first verify device exists
	var exists int
	err := r.sqlDB.QueryRowContext(
		ctx,
		`SELECT 1 FROM device WHERE id = ? LIMIT 1`,
		data.DeviceID,
	).Scan(&exists)
	if err != nil {
		return err
	}

	// then insert reading
	res, err := r.createStmt.ExecContext(ctx, data.DeviceID, data.Type, data.Value, data.CreatedAt)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	data.ID = int(id)

	return nil
}

func (r *ReadingRepository) ReadAllByDeviceId(deviceId string, ctx context.Context) ([]*models.Reading, error) {
	rows, err := r.readStmt.QueryContext(ctx, deviceId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var readings []*models.Reading
	for rows.Next() {
		var d models.Reading
		err := rows.Scan(&d.ID, &d.DeviceID, &d.Type, &d.Value, &d.CreatedAt)
		if err != nil {
			return nil, err
		}
		readings = append(readings, &d)
	}
	return readings, nil
}

func (r *ReadingRepository) Delete(data *models.Reading, ctx context.Context) (int64, error) {
	res, err := r.deleteStmt.ExecContext(ctx, data.ID)
	if err != nil {
		return 0, err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	return rowsAffected, nil
}
