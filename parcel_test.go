package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	if err != nil {
		t.Fatalf("add: ошибка добавления посылки: %v", err)
	}
	if id == 0 {
		t.Fatalf("add: ошибка id: нет идентификатора")
	}
	parcel.Number = id

	// get
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel
	get, err := store.Get(id)
	if err != nil {
		t.Fatalf("get: ошибка получения: %v", err)
	}
	if get.Number != parcel.Number || get.Client != parcel.Client || get.Status != parcel.Status || get.Address != parcel.Address || get.CreatedAt != parcel.CreatedAt {
		t.Errorf("get parcel: несовпадение значения: %#v", get)
	}

	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что посылку больше нельзя получить из БД
	if err := store.Delete(id); err != nil {
		t.Fatalf("delete: ошибка удаления: %v", err)
	}

	// после удаления должна быть ошибка
	if _, err := store.Get(id); err == nil {
		t.Fatalf("delete: посылка не удалилась")
	}
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()
	// add
	id, err := store.Add(parcel)
	if err != nil {
		t.Fatalf("add: ошибка добавления посылки: %v", err)
	}
	if id == 0 {
		t.Fatalf("add: ошибка id: нет идентификатора")
	}

	// set address
	newAddress := "тестовыйадресс"
	if err := store.SetAddress(id, newAddress); err != nil {
		t.Fatalf("set address: ошибка обновления адреса: %v", err)
	}

	// check
	get, err := store.Get(id)
	if err != nil {
		t.Fatalf("get: ошибка получения: %v", err)
	}
	if get.Address != newAddress {
		t.Errorf("address: ожидали %q, получили %q", newAddress, get.Address)
	}
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	if err != nil {
		t.Fatalf("add: ошибка добавления посылки: %v", err)
	}
	if id == 0 {
		t.Fatalf("add: ошибка id: нет идентификатора")
	}

	// set status
	newStatus := ParcelStatusSent
	if err := store.SetStatus(id, newStatus); err != nil {
		t.Fatalf("set status: ошибка обновления статуса: %v", err)
	}

	// check
	get, err := store.Get(id)
	if err != nil {
		t.Fatalf("get: ошибка получения: %v", err)
	}
	if get.Status != newStatus {
		t.Errorf("status: ожидали %q, получили %q", newStatus, get.Status)
	}
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же id клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		if err != nil {
			t.Fatalf("add %d: ошибка добавления посылки: %v", i, err)
		}
		if id == 0 {
			t.Fatalf("add %d: ошибка id: нет идентификатора", i)
		}

		parcels[i].Number = id
		parcelMap[id] = parcels[i]
	}

	// get by client
	// получите список посылок по идентификатору клиента, сохранённого в переменной client
	// убедитесь в отсутствии ошибки
	// убедитесь, что количество полученных посылок совпадает с количеством добавленных
	storedParcels, err := store.GetByClient(client)
	if err != nil {
		t.Fatalf("get by client: ошибка получения: %v", err)
	}
	if len(storedParcels) != len(parcels) {
		t.Fatalf("get by client: ожидали %d посылок, получили %d", len(parcels), len(storedParcels))
	}

	// check
	for _, parcel := range storedParcels {
		// в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
		// убедитесь, что все посылки из storedParcels есть в parcelMap
		// убедитесь, что значения полей полученных посылок заполнены верно
		wanted, ok := parcelMap[parcel.Number]
		if !ok {
			t.Fatalf("get by client: неожиданная посылка в результатах: %#v", parcel)
		}

		if parcel.Client != wanted.Client ||
			parcel.Status != wanted.Status ||
			parcel.Address != wanted.Address ||
			parcel.CreatedAt != wanted.CreatedAt {
			t.Errorf("get by client: неверные данные посылки: получили %#v, хотели %#v", parcel, wanted)
		}
	}
}
