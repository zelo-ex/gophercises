package main

import (
	"fmt"
	"log"
	"strconv"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "123456"
	dbname   = "phone_db"
)

func convPureNumber(str string) string {
	num := 0
	for _, c := range str {
		if '0' <= c && c <= '9' {
			num = (num << 3) + (num << 1) + int(c-'0')
		}
	}
	return strconv.Itoa(num)
}

type PhoneStruct struct {
	Id    int    `db:"id"`
	Phone string `db:"phone"`
}

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	phoneInfo := fmt.Sprintf("host=%s port=%d user=%s"+
		" password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)
	db, err := sqlx.Connect("postgres", phoneInfo)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		err = db.Close()
		if err != nil {
			log.Fatal(err)
		}
	}()

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec("SELECT COUNT(*) FROM pg_class " +
		"WHERE relname='phone_numbers';")
	if err != nil {
		log.Fatal(err)
	}

	rows, err := db.Queryx("SELECT * FROM phone_numbers;")
	if err != nil {
		log.Fatal(err)
	}
	for rows.Next() {
		var p PhoneStruct
		err = rows.StructScan(&p)
		if err != nil {
			log.Fatal(err)
		}
		cleanPhone := convPureNumber(p.Phone)
		if cleanPhone == p.Phone {
			continue
		}
		var cnt int
		err = db.QueryRowx("SELECT COUNT(*) FROM phone_numbers "+
			"WHERE phone=$1",
			cleanPhone).Scan(&cnt)
		if err != nil {
			log.Fatal(err)
		}

		if cnt != 0 {
			_, err = db.Exec("DELETE FROM phone_numbers "+
				"WHERE id=$1", p.Id)
		} else {
			_, err = db.Exec("UPDATE phone_numbers "+
				"SET phone=$1 "+
				"WHERE id=$2",
				cleanPhone, p.Id)
		}
		if err != nil {
			log.Fatal(err)
		}
	}
}
