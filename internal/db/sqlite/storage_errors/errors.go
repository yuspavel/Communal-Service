package storage_errors

import (
	"errors"
)

var (
	ErrCustomerNotFound    = errors.New("customer not found")
	ErrPropertyNotFound    = errors.New("propertyNotFound")
	ErrPopertyTypeNotFound = errors.New("propertyTypeNotFound")
	ErrServiceNotFound     = errors.New("service not found")
	ErrMeterNotFound       = errors.New("meter not found")
	ErrBillNotFound        = errors.New("bill not found")
	ErrBillItemNotFound    = errors.New("bill item not found")
	ErrReadingNotFound     = errors.New("reading not found")
	ErrPaymentNotFound     = errors.New("payment not found")

	/*ErrPropertyTypeAlreadyExist = errors.New("property type already exist")
	ErrServiceAlreadyExist      = errors.New("service already exist")
	ErrMeterAlreadyExist        = errors.New("meter already exist")
	ErrBillAlreadyExist         = errors.New("bill already exist")
	ErrBillItemAlreadyExist     = errors.New("bill item already exist")
	ErrReadingAlreadyExist      = errors.New("reading already exist")
	ErrPaymentAlreadyExist      = errors.New("payment already exist")*/

	ErrNotUniqueValue = errors.New("UNIQUE constraint failed")

	ErrForeignKeyConstraint = errors.New("FOREIGN KEY constraint failed")

	ErrNoRows = errors.New("no records found")
)
