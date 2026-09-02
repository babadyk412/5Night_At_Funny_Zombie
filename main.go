package main

import (
	"fmt"
)

func main() {
	db, err := connectDb("db.db")
	if err != nil {
		fmt.Println(err, "ашибка")
		return
	}
	fmt.Println(db)

	pe := Player{
		Live: true,
		Hand: true,
		Leg:  true,
		Key:  false,
	}
	var t int
	fmt.Scan(&t)
	if t == 1 {
		pe.addNewPlayer(db)
	}

	Game(&pe, db)

}
