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
    randSource = rand.NewSource(time.Now().UnixNano())
    randRange  = rand.New(randSource)
)

func getTestParcel() Parcel {
    return Parcel{
        Client:    1000,
        Status:    ParcelStatusRegistered,
        Address:   "test",
        CreatedAt: time.Now().UTC().Format(time.RFC3339),
    }
}

// openTestDB — вспомогательная функция: открывает БД и создаёт таблицу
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

func TestAddGetDelete(t *testing.T) {
    // prepare
    db := openTestDB(t)         // ← используем вспомогательную функцию
    store := NewParcelStore(db) // ← создаём store
    parcel := getTestParcel()

    // add
    id, err := store.Add(parcel)
    require.NoError(t, err)
    require.NotZero(t, id)

    // get
    stored, err := store.Get(id)
    require.NoError(t, err)
    require.Equal(t, id, stored.Number)
    require.Equal(t, parcel.Client, stored.Client)
    require.Equal(t, parcel.Status, stored.Status)
    require.Equal(t, parcel.Address, stored.Address)
    require.Equal(t, parcel.CreatedAt, stored.CreatedAt)

    // delete
    err = store.Delete(id)
    require.NoError(t, err)

    // проверяем что посылки больше нет
    _, err = store.Get(id)
    require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestSetAddress(t *testing.T) {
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

func TestSetStatus(t *testing.T) { // ← только одна функция с этим именем!
    // prepare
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
    // prepare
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
