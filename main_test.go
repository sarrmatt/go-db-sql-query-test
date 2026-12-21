package main

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func Test_SelectClient_WhenOk(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	require.NoError(t, err)
	defer db.Close()

	clientID := 1

	cl, err := selectClient(db, clientID)

	require.NoError(t, err)

	assert.Equal(t, clientID, cl.ID)

	assert.NotEmpty(t, cl.FIO)
	assert.NotEmpty(t, cl.Login)
	assert.NotEmpty(t, cl.Birthday)
	assert.NotEmpty(t, cl.Email)
}

func Test_SelectClient_WhenNoClient(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	require.NoError(t, err)
	defer db.Close()

	clientID := -1

	cl, err := selectClient(db, clientID)

	require.ErrorIs(t, err, sql.ErrNoRows)

	assert.Zero(t, cl.ID)
	assert.Empty(t, cl.FIO)
	assert.Empty(t, cl.Login)
	assert.Empty(t, cl.Birthday)
	assert.Empty(t, cl.Email)
}

func Test_InsertClient_ThenSelectAndCheck(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	require.NoError(t, err)
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	id, err := insertClient(db, cl)

	cl.ID = id

	require.NotZero(t, id)
	require.NoError(t, err)

	clCheck, err := selectClient(db, cl.ID)

	require.NoError(t, err)

	assert.Equal(t, cl.ID, clCheck.ID)
	assert.Equal(t, cl.FIO, clCheck.FIO)
	assert.Equal(t, cl.Login, clCheck.Login)
	assert.Equal(t, cl.Birthday, clCheck.Birthday)
	assert.Equal(t, cl.Email, clCheck.Email)
}

func Test_InsertClient_DeleteClient_ThenCheck(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	require.NoError(t, err)
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	id, err := insertClient(db, cl)

	cl.ID = id

	require.NotZero(t, id)
	require.NoError(t, err)

	_, err = selectClient(db, cl.ID)
	require.NoError(t, err)

	err = deleteClient(db, cl.ID)
	require.NoError(t, err)

	_, err = selectClient(db, cl.ID)
	require.ErrorIs(t, err, sql.ErrNoRows)
}
