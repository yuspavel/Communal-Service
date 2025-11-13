package utils

import (
	"communal-service/internal/db/sqlite/storage_errors"
	"fmt"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func WrapSQLError(err error) (uint, error) {
	if sqliteErr, ok := err.(*sqlite.Error); ok { //----------Попытка конвертировать ошибку к типу sqlite.Error. Если успешно, то..
		code := sqliteErr.Code() //---------------------------излекаем код ошибки из самой ошибки

		fmt.Printf("\n###### 💥Получил код ошибки %d: %s 💥\n", code, sqliteErr.Error())

		switch code { //-------------------------------------Проводим анализ кода ошибки в зависимости от результата возвращаем результат функции. В данном случае разница только в возвращаемой ошибке
		case sqlite3.SQLITE_CONSTRAINT_UNIQUE:
			return 0, storage_errors.ErrNotUniqueValue
		case sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY:
			return 0, storage_errors.ErrForeignKeyConstraint
		default:
			return 0, sqliteErr
		}
	}
	return 0, err
}
