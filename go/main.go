package main

import (
	"bufio"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/go-sql-driver/mysql"
)

var SqlDbConnection *sql.DB
const getForeignKeyConstraintsQuery = `SELECT
CONSTRAINT_NAME AS foreign_key_name,
TABLE_NAME AS child_table,
COLUMN_NAME AS child_column,
REFERENCED_TABLE_NAME AS parent_table,
REFERENCED_COLUMN_NAME AS parent_column
FROM
INFORMATION_SCHEMA.KEY_COLUMN_USAGE
WHERE
REFERENCED_TABLE_NAME IS NOT NULL
AND TABLE_SCHEMA = ?;`

type ForeignKeyEntry struct {
	ForeignKeyName string
	ChildTable string
	ChildColumn string
	ParentTable string
	ParentColumn string
}

func GetForeignKeysConstraints (c *sql.DB) (entries []ForeignKeyEntry, err error) {
	rows, err := c.Query(getForeignKeyConstraintsQuery, os.Getenv("DATABASE_NAME"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			panic(fmt.Sprintf("No Foreign Key Constraints In Database: %s", os.Getenv("DATABASE_NAME")))
		}
		return nil, err
	}
	entries = []ForeignKeyEntry{}
	var fk ForeignKeyEntry = ForeignKeyEntry{}
	for rows.Next() {
		err = rows.Scan(&fk.ForeignKeyName, &fk.ChildTable, &fk.ChildColumn, &fk.ParentTable, &fk.ParentColumn)
		if err != nil {
			panic("error scanning foreign keys entries")
		}
		entries = append(entries, fk)
	}
	return entries, nil
}

func GetDbPort() int {
	port, err := strconv.Atoi(os.Getenv("DATABASE_PORT"))
	if err != nil {
		panic("specified db port is not a number")
	}

	return port
}
func ConnectToDatabase () {
	port := GetDbPort()
	_ = mysql.MySQLDriver{}
    conn, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", os.Getenv("DATABASE_USER"), os.Getenv("DATABASE_USER_PASSWORD"), os.Getenv("DATABASE_HOST"), port, os.Getenv("DATABASE_NAME")))
    if err != nil {
        panic(err.Error())
    }
	err = conn.Ping()
	if err != nil {
		panic(err.Error())
	}
	SqlDbConnection = conn
    fmt.Print("Successfully Connected To MySql Database!\n")
}
func WriteIndexesToFileFromForeignKeys (fks []ForeignKeyEntry, fileName string) {
	file, err := os.OpenFile(fileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    if err != nil {
		panic("error opening indexes files to write into")
    }
    defer file.Close()

    writer := bufio.NewWriter(file)

    for _, fk := range fks {
		_, err := writer.WriteString(fmt.Sprintf("ALTER TABLE %s DROP FOREIGN KEY %s;", fk.ChildTable, fk.ForeignKeyName) + "\n")
        if err != nil {
			panic(fmt.Sprintf("error writing line to file : %s", err.Error()))
        }
        _, err = writer.WriteString(fmt.Sprintf("CREATE INDEX idx_%s_%s ON %s (%s);", fk.ChildTable, fk.ChildColumn, fk.ChildTable, fk.ChildColumn) + "\n")
        if err != nil {
			panic(fmt.Sprintf("error writing line to file : %s", err.Error()))
        }
    }

    // Ensure all buffered data is written to the file
    if err := writer.Flush(); err != nil {
        fmt.Println("Error flushing buffer:", err)
    }

    fmt.Println("Lines written to file successfully.")
}

func main () {
	ConnectToDatabase()
    defer SqlDbConnection.Close()
	fks, err := GetForeignKeysConstraints(SqlDbConnection)
	if err != nil {
		panic(err.Error())
	}
	WriteIndexesToFileFromForeignKeys(fks, "indexes.sql")
}