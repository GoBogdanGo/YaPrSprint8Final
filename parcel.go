package main

import (
	"database/sql"
	"errors"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) { // добавляет посылку и возвращает её номер

	// Вставляем новые строки
	res, err := s.db.Exec(
		`INSERT INTO parcel (client, status, address, created_at)
         VALUES (:client, :status, :address, :created_at)`,
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created_at", p.CreatedAt),
	)
	if err != nil {
		return 0, err
	}
	// получаем айдишник последней записи
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) { // возвращает одну посылку по номеру
	p := Parcel{}
	row := s.db.QueryRow(
		`SELECT number, client, status, address, created_at
         FROM parcel
         WHERE number = :number`,
		sql.Named("number", number),
	)
	err := row.Scan(
		&p.Number,
		&p.Client,
		&p.Status,
		&p.Address,
		&p.CreatedAt,
	)
	if err != nil {
		// Если строка пустая
		return Parcel{}, err
	}

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) { // возвращает все посылки клиента

	rows, err := s.db.Query(
		`SELECT number, client, status, address, created_at
         FROM parcel
         WHERE client = :client`,
		sql.Named("client", client),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []Parcel

	// Идём по всем строкам
	for rows.Next() {
		var p Parcel
		err = rows.Scan(
			&p.Number,
			&p.Client,
			&p.Status,
			&p.Address,
			&p.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		res = append(res, p)
	}

	// проверяем на ошибки
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error { // обновляет статус посылки
	_, err := s.db.Exec("UPDATE parcel SET status = :status WHERE number = :number",
		sql.Named("status", status),
		sql.Named("number", number),
	)
	return err
}

func (s ParcelStore) SetAddress(number int, address string) error { // меняем адлрес у зарегистрированной посылки
	// находим посылку, получаем статус
	p, err := s.Get(number)
	if err != nil {
		return err
	}

	if p.Status != ParcelStatusRegistered {
		return errors.New("смена адреса у незарегистрированной посылки, status != registered")
	}
	_, err = s.db.Exec("UPDATE parcel SET address = :address WHERE number = :number",
		sql.Named("address", address),
		sql.Named("number", number),
	)
	return err
}

func (s ParcelStore) Delete(number int) error { // удаляем только зарегистрированную посылку
	p, err := s.Get(number)
	if err != nil {
		return err
	}

	if p.Status != ParcelStatusRegistered {
		return errors.New("ошибка удаления незарегистрированной посылки, status != registered")
	}
	_, err = s.db.Exec("DELETE FROM parcel WHERE number = :number",
		sql.Named("number", number),
	)
	return err
}
