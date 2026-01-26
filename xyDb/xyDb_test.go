package xyDb

import (
	"fmt"
	"testing"
)

func TestDbService_Init(t *testing.T) {

	DService.DbAccess = &DbAccess{}
    actual, err := DService.Init(nil, DbStructure{})
    expected := ""

    // Check for the expected result
    if err != nil {
        t.Error("Service.Init(nil, DbStructure{}) err expected an nil, but got error")
    }
    if actual != expected {
        // Report an error if the result is not as expected
        t.Errorf("DService.Init(nil, DbStructure{}) = %s; want %s", actual, expected)
    }
}
func TestDbService_SetConnect(t *testing.T) {

	DService.DbAccess = &DbAccess{}
    err := DService.Set("")

    // Check for the expected result
    if err == nil {
        t.Error("DService.Set(\"\") err expected an error, but got nil")
    }
}
func TestDbService_ExSql(t *testing.T) {

	DService.DbAccess = &DbAccess{}
    err := DService.ExSql("")
	expectedErrmsg := "No database conntection"

    // Check for the expected result
    if err == nil {
        t.Error(fmt.Printf("DService.ExSql(\"\") err expected an error: %s, but got nil", expectedErrmsg))
    }
}
func TestDbService_Query(t *testing.T) {

	DService.DbAccess = &DbAccess{}
    result, err := DService.Query("")
	expectedErrmsg := "No database conntection"

    // Check for the expected result
    if err == nil {
        t.Error(fmt.Printf("DService.Query(\"\") err expected an error: %s, but got nil", expectedErrmsg))
    }
    if result != nil {
        t.Error(fmt.Printf("DService.Query(\"\") expected nil, but got result"))
    }
}
func TestDbAccess_FieldScript(t *testing.T) {

	DService.DbAccess = &DbAccess{}
	field := DbField{
			FieldName: "F1",
			DataType: "string",
			Length: 10,
			IsKey: true,
		}
    result, err := DService.DbAccess.FieldScript(field)
	expectedResult := fmt.Sprintf("%s %s", 
		field.FieldName, 
		fmt.Sprintf("char varying(%d) ", field.Length),
	)

    // Check for the expected result
    if err != nil {
        t.Error(fmt.Printf("DbAccess.FieldScript err expected an nil %s, but got error", expectedResult))
    }
    if result != expectedResult {
        t.Error(fmt.Printf("DbAccess.FieldScript result: %s, but got: %s", result, expectedResult))
    }
}
func TestDbAccess_TableScript(t *testing.T) {

	DService.DbAccess = &DbAccess{}
	table := DbTable{
			TableName: "table1",
			Fields: []DbField{
				{
					FieldName: "F1",
					DataType: "string",
					Length: 10,
					IsKey: true,
				},
				{
					FieldName: "F2",
					DataType: "string",
					Length: 10,
					IsKey: false,
				},
			},
		}
    result, err := DService.DbAccess.TableScript(table)
	expectedResult := fmt.Sprintf("create table %s(%s,%s,constraint PK_%s primary key (%s))", table.TableName, 
		"F1 char varying(10) ", 
		"F2 char varying(10) ", 
		table.TableName, 
		"F1", 
	)

    // Check for the expected result
    if err != nil {
        t.Error(fmt.Printf("DbAccess.TableScript err expected an nil %s, but got error", expectedResult))
    }
    if result != expectedResult {
        t.Error(fmt.Printf("DbAccess.TableScript result: %s, but got: %s", result, expectedResult))
    }
}
func TestDbAccess_DbScript(t *testing.T) {

	DService.DbAccess = &DbAccess{}
	db := DbStructure{
		DbName: "test",
		Tables: []DbTable{
			{
				TableName: "table1",
				Fields: []DbField{
					{
						FieldName: "F1",
						DataType: "string",
						Length: 10,
						IsKey: true,
					},
					{
						FieldName: "F2",
						DataType: "string",
						Length: 10,
						IsKey: false,
					},
				},
			},
			{
				TableName: "table2",
				Fields: []DbField{
					{
						FieldName: "F1",
						DataType: "string",
						Length: 10,
						IsKey: true,
					},
					{
						FieldName: "F2",
						DataType: "string",
						Length: 10,
						IsKey: false,
					},
				},
			},
		},
	}
    result, err := DService.DbAccess.DbScript(db)
	expectedResult := fmt.Sprintf("create table %s(%s,%s,constraint PK_%s primary key (%s))", 
	    db.Tables[0].TableName, 
		"F1 char varying(10) ", 
		"F2 char varying(10) ", 
		db.Tables[0].TableName, 
		"F1", 
	)
	expectedResult = expectedResult + ";" +
		fmt.Sprintf("create table %s(%s,%s,constraint PK_%s primary key (%s))", 
		db.Tables[1].TableName, 
		"F1 char varying(10) ", 
		"F2 char varying(10) ", 
		db.Tables[1].TableName, 
		"F1", 
	) + ";"

    // Check for the expected result
    if err != nil {
        t.Error(fmt.Printf("DbAccess.DbScript err expected an nil %s, but got error", expectedResult))
    }
    if result != expectedResult {
        t.Error(fmt.Printf("DbAccess.DbScript result: %s, but got: %s", result, expectedResult))
    }
}
