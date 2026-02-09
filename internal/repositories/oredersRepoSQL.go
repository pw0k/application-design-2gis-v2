package repositories

import (
	"context"
	"database/sql"
	"example/internal/domain"
)

const CreateRoomsTableSQL = `
CREATE TABLE IF NOT EXISTS rooms (
	id           BIGSERIAL PRIMARY KEY,
	hotel_id     TEXT NOT NULL,
	room_type_id TEXT NOT NULL,
	UNIQUE (hotel_id, room_type_id)
);`

const CreateBookingsTableSQL = `
CREATE TABLE IF NOT EXISTS room_bookings (
	id        BIGSERIAL PRIMARY KEY,
	room_id   BIGINT NOT NULL REFERENCES rooms(id),
	date_from DATE NOT NULL,
	date_to   DATE NOT NULL,
	CHECK (date_from < date_to)
);`

type RoomsRepository interface {
	CreateBookingTx(ctx context.Context, order *domain.Order) error
}

type RoomsSQLRepo struct {
	db *sql.DB
}

func (r *RoomsSQLRepo) CreateBookingTx(ctx context.Context, order *domain.Order) error {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var roomID int64
	err = tx.QueryRowContext(ctx, `
		SELECT id
		FROM rooms
		WHERE hotel_id = $1 AND room_type_id = $2
	`, order.HotelID, order.RoomTypeID).Scan(&roomID)
	if err != nil {
		return err
	}

	// lock пересекающихся бронирований
	rows, err := tx.QueryContext(ctx, `
		SELECT id
		FROM room_bookings
		WHERE room_id = $1
		  AND date_from < $3
		  AND date_to > $2
		FOR UPDATE
	`, roomID, order.From, order.To)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		return domain.ErrRoomNotAvailable
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO room_bookings (room_id, date_from, date_to)
		VALUES ($1, $2, $3)
	`, roomID, order.From, order.To)
	if err != nil {
		return err
	}

	return tx.Commit()
}
