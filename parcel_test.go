package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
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
func openTestDB(t *testing.T) *sql.DB {
    t.Helper()
    db, err := sql.Open("sqlite", "tracker.db")
    require.NoError(t, err)
    _, err = db.Exec(`CREATE TABLE IF NOT EXISTS parcel (
        number     INTEGER PRIMARY KEY AUTOINCREMENT,
        client     INTEGER,
        status     TEXT,
        address    TEXT,
        created_at TEXT
    )`)
    require.NoError(t, err)
    return db
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db, err := // настройте подключение к БД
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
    id, err := store.Add(parcel)
    require.NoError(t, err)
    require.NotZero(t, id)

	// get
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel
    stored, err := store.Get(id)
    require.NoError(t, err)
    require.Equal(t, id, stored.Number)
    require.Equal(t, parcel.Client, stored.Client)
    require.Equal(t, parcel.Status, stored.Status)
    require.Equal(t, parcel.Address, stored.Address)
    require.Equal(t, parcel.CreatedAt, stored.CreatedAt)

	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	 err = store.Delete(id)
    require.NoError(t, err)

	// проверьте, что посылку больше нельзя получить из БД
	_, err = store.Get(id)
    require.ErrorIs(t, err, sql.ErrNoRows)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := // настройте подключение к БД

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора

	// set address
	// обновите адрес, убедитесь в отсутствии ошибки
	newAddress := "new test address"

	// check
	// получите добавленную посылку и убедитесь, что адрес обновился
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db := openTestDB(t)
    store := NewParcelStore(db)
    parcel := getTestParcel()

    // add
    id, err := store.Add(parcel)
    require.NoError(t, err)
    require.NotZero(t, id)

    // set address
    newAddress := "new test address"
    err = store.SetAddress(id, newAddress)
    require.NoError(t, err)

    // check
    stored, err := store.Get(id)
    require.NoError(t, err)
    require.Equal(t, newAddress, stored.Address)
}

func TestSetStatus(t *testing.T) {
    db := openTestDB(t)
    store := NewParcelStore(db)
    parcel := getTestParcel()

    // add
    id, err := store.Add(parcel)
    require.NoError(t, err)
    require.NotZero(t, id)

    // set status
    err = store.SetStatus(id, ParcelStatusSent)
    require.NoError(t, err)

    // check
    stored, err := store.Get(id)
    require.NoError(t, err)
    require.Equal(t, ParcelStatusSent, stored.Status)
}

func TestGetByClient(t *testing.T) {
    db := openTestDB(t)
    store := NewParcelStore(db)

    parcels := []Parcel{
        getTestParcel(),
        getTestParcel(),
        getTestParcel(),
    }
    parcelMap := map[int]Parcel{}

    client := randRange.Intn(10_000_000)
    parcels[0].Client = client
    parcels[1].Client = client
    parcels[2].Client = client

    // add
    for i := 0; i < len(parcels); i++ {
        id, err := store.Add(parcels[i])
        require.NoError(t, err)
        require.NotZero(t, id)

        parcels[i].Number = id
        parcelMap[id] = parcels[i]
    }

    // get by client
    storedParcels, err := store.GetByClient(client)
    require.NoError(t, err)
    require.Equal(t, len(parcels), len(storedParcels))

    // check
    for _, p := range storedParcels {
        expected, ok := parcelMap[p.Number]
        require.True(t, ok, "посылка с number=%d не найдена в parcelMap", p.Number)
        require.Equal(t, expected.Client, p.Client)
        require.Equal(t, expected.Status, p.Status)
        require.Equal(t, expected.Address, p.Address)
        require.Equal(t, expected.CreatedAt, p.CreatedAt)
    }
}
