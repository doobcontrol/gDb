package xyDb

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

var DService *DbService = &DbService{}

// DbService definition
type DbService struct {
	DbAccess IDbAccess
}

func (dbs *DbService) Init(initPars *map[string]string, dbStru DbStructure) (string, error) {
	connectString, err := dbs.DbAccess.InitDb(initPars, dbStru)
	if err != nil {
		return "", err
	}
	return connectString, nil
}
func (dbs *DbService) Set(dataSourceName string) error {	
	return dbs.DbAccess.SetConnect(dataSourceName)
}
func (dbs *DbService) ExSql(sql string) error {
	return dbs.DbAccess.ExSql(sql)
}
func (dbs *DbService) Query(sql string) (*[]map[string]interface{}, error) {
	return dbs.DbAccess.Query(sql)
}

/* define DbAccess interface */
type IDbAccess interface {
	InitDb(initPars *map[string]string, dbStructure DbStructure) (string, error)
	SetDriverName(driverName string)
	SetConnect(connectString string) error
	Close() error

	ExSql(sql string) error
	Query(sql string) (*[]map[string]interface{}, error)

	DbScript(dbStructure DbStructure) (string, error)
	TableScript(dbTable DbTable) (string, error)
	FieldScript(dbField DbField) (string, error)
}

// Define base DbAccess
type DbAccess struct {
	Db           *sql.DB
	DbDriverName string
}

func (dba *DbAccess) InitDb(initPars *map[string]string, dbStructure DbStructure) (string, error) {

	return "", nil
}
func (dba *DbAccess) SetConnect(connectString string) error {	
	if dba.DbDriverName == "" {
		return errors.New("No DbDriverName set")
	}
	db, err := sql.Open(dba.DbDriverName, connectString)
	if err != nil {
		return err
	}
	
	err = db.Ping()
	if err != nil {
		return err
	}

	dba.Db = db
	return nil
}
func (dba *DbAccess) SetDriverName(driverName string) {
	dba.DbDriverName = driverName
}
func (dba *DbAccess) Close() error  {
	if dba.Db == nil {
		return errors.New("No database conntection")
	}
	return dba.Db.Close()
}
func (dba *DbAccess) ExSql(sql string) error {
	if dba.Db == nil {
		return errors.New("No database conntection")
	}
	_, err := dba.Db.Exec(sql)
	return err
}
func (dba *DbAccess) Query(sql string) (*[]map[string]interface{}, error) {
	if dba.Db == nil {
		return nil, errors.New("No database conntection")
	}
	// Query data
	rows, err := dba.Db.Query(sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	// Create a slice of interface{} to hold the column values for the current row
	values := make([]interface{}, len(columns))
	// Create another slice to hold pointers to the values (needed for rows.Scan)
	scanArgs := make([]interface{}, len(values))
	for i := range values {
		scanArgs[i] = &values[i]
	}

	var retData []map[string]interface{}
	for rows.Next() { // Iterate through the result set
		if err := rows.Scan(scanArgs...); err != nil {
			return nil, err
		}

		rowMap := make(map[string]interface{})
		for i, colName := range columns {
			// Dereference the pointer to get the actual value
			val := values[i]

			// The value will be of a driver-specific type (e.g., []byte for string/text, int64 for int)
			// You may need type assertions or use sql.RawBytes for dynamic type handling
			if b, ok := val.([]byte); ok {
				rowMap[colName] = string(b)
			} else {
				rowMap[colName] = val
			}
		}

		retData = append(retData, rowMap)
	}

	return &retData, nil
}

// Db structure data define
type DbStructure struct {
	DbName string
	Tables []DbTable
}
type DbTable struct {
	TableName string
	Fields    []DbField
}
type DbField struct {
	FieldName string
	DataType  string
	Length int
	IsKey bool
}

func (dba *DbAccess) DbScript(dbStructure DbStructure) (string, error) {
	var builder strings.Builder

	for _, table := range dbStructure.Tables {
		tScript, err := dba.TableScript(table)
		if err != nil {
			return "", err
		}
		builder.WriteString(fmt.Sprintf("%s;", tScript))
	}

	return builder.String(), nil
}
func (dba *DbAccess) TableScript(dbTable DbTable) (string, error) {
	var builder, keyBuilder strings.Builder

	builder.WriteString(fmt.Sprintf("create table %s(", dbTable.TableName))

	for _, field := range dbTable.Fields {
		fScript, err := dba.FieldScript(field)
		if err != nil {
			return "", err
		}
		builder.WriteString(fScript)
		builder.WriteString(",")
		if field.IsKey {
			if keyBuilder.Len() != 0 {
				keyBuilder.WriteString(",")
			}
			keyBuilder.WriteString(field.FieldName)
		}
	}

	builder.WriteString(fmt.Sprintf("constraint PK_%s primary key (%s))", dbTable.TableName, keyBuilder.String()))

	return builder.String(), nil
}
func (dba *DbAccess) FieldScript(dbField DbField) (string, error) {
	var builder strings.Builder

	builder.WriteString(dbField.FieldName)
    builder.WriteString(" ")

	switch(dbField.DataType){
	case "string":
		builder.WriteString(fmt.Sprintf("char varying(%d) ", dbField.Length))
	case "int":
		builder.WriteString("int ")
	case "float":
		builder.WriteString("float ")
	case "date":
		builder.WriteString("datetime ")
	default:
		builder.WriteString(dbField.DataType)
		builder.WriteString(" ")
	}

	return builder.String(), nil
}
