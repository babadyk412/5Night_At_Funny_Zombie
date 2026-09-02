package main

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

func connectDb(name string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", name)
	if err != nil {
		fmt.Println("Ошибка подключения:", err)
		return nil, err
	}
	return db, nil
}

func (p *Player) addNewPlayer(db *sql.DB) {
	fmt.Println("Как тебя зовут?")
	var name string
	fmt.Scan(&name)

	Live := true

	query := `INSERT INTO players (name,Live) VALUES (?,?) `

	_, err := db.Exec(query, name, Live)
	if err != nil {
		fmt.Println("ошибка при добавлении персонажа", err)
		return
	}
	fmt.Printf("создан персонаж с именем %s\n", name)
}

func (p *Player) DeletePlayer(db *sql.DB, name string) {
	query := `DELETE FROM players WHERE name = ?`

	_, err := db.Exec(query, name)
	if err != nil {
		fmt.Println("Ошибка удаления:", err)
		return
	}

	fmt.Println("Игрок удалён")
}
