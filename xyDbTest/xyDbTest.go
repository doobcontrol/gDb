package main

import (
	"fmt"
	"github.com/doobcontrol/gDb/xyDb"
)

func main() {
	sAccess := testAccess{}
	sAccess.DbDriverName = "sqlite"
	dbStru := xyDb.DbStructure{
		DbName: "test",
		Tables: []xyDb.DbTable{
			{
				TableName: "table1",
				Fields: []xyDb.DbField{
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
				Fields: []xyDb.DbField{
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
	initPars := map[string]string{S_dbFile:"./test.db"}
	connectString, err := sAccess.InitDb(initPars, dbStru)
	if err != nil {
		fmt.Println("xyDb Library test error: ", err)
	} else{
		fmt.Println("xyDb Library test done,connectString: ", connectString)
	}
}


 // Define testAccess
 const S_dbFile = "dbFile"
 type testAccess struct{
    xyDb.DbAccess
 }
 func (dba *testAccess) InitDb(initPars map[string]string, dbStructure xyDb.DbStructure) (string, error) {
	// open connect
	fmt.Println("open connect for InitDb: ")
	fmt.Println("DbDriverName: ", dba.DbDriverName)
	fmt.Println("Connect string: ", initPars[S_dbFile])

    dScript, err := dba.DbScript(dbStructure)
	if err != nil {
        return "", err
	}
	fmt.Println("Create and execute sql script: ", dScript)

	fmt.Println("Create connect string and use it to connect to db")

	fmt.Println("set the connect to dba.Db")

    return initPars[S_dbFile], nil
 }