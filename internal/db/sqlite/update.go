package sqlitedb

import (
	"communal-service/internal/db/sqlite/storage_errors"
	"communal-service/internal/models"
	"context"
	"fmt"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const updateCustomer = `update Customer set name=?, phone=? where id=?`
const updateProperty = `update Property set address=? where id=?`
const updatePropertyType = `update PropertyType set ptype=? where id=?`
const updateService = `update Service set name=?, unit=?, type_id=? where id=?`
const updateAccount = `update Account set account=? where id=?`
const updateMeter = `update Meter set install_date=?, serial=? where id=?`
const updateBill = `update Bill set period_start=?, period_end=?, amount=?, paid=? where id=?`
const updateBillItem = `update BillItem set amount=?, rate=?, sum=? where id=?`
const updateReading = `update Reading set reading_date=?, value=?,transmitted=? where id=?`
const updatePayment = `update Payment set date=?,amount=? where id=?`

type uCustomerParams struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
}
type uPropertyParams struct {
	ID      uint   `json:"id"`
	Address string `json:"address"`
}
type uPropertyTypeParams struct {
	ID    uint   `json:"id"`
	PType string `json:"ptype"`
}
type uServiceParams struct {
	ID     uint   `json:"id"`
	Name   string `json:"name"`
	Unit   string `json:"unit"`
	TypeID int    `json:"type_id"`
}
type uAccountparams struct {
	ID      uint `json:"id"`
	Account int  `json:"account"`
}
type uMeterParams struct {
	ID          uint      `json:"id"`
	InstallDate time.Time `json:"install_date"`
	Serial      string    `json:"serial"`
}
type uBillParams struct {
	ID          uint      `json:"id"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
	Amount      float64   `json:"amount"`
	Paid        bool      `json:"paid"`
}
type uBillItemParams struct {
	ID     uint    `json:"id"`
	Amount float64 `json:"amount"`
	Rate   float64 `json:"rate"`
	Sum    float64 `json:"sum"`
}
type uReadingParams struct {
	ID          uint      `json:"id"`
	ReadingDate time.Time `json:"reading_date"`
	Value       int       `json:"value"`
	Transmitted bool      `json:"transmitted"`
}
type uPaymentParams struct {
	ID     uint      `json:"id"`
	Date   time.Time `json:"date"`
	Amount float64   `json:"amount"`
}

func (s *Storage) UpdateCustomer(ctx context.Context, params uCustomerParams) error {
	const op = "sqlitedb.UpdateCustomer"
	stmt, err := s.db.Prepare(updateCustomer)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(ctx, params.Name, params.Phone, params.ID)

	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}

func (s *Storage) UpdateProperty(ctx context.Context, params uPropertyParams) (*models.Property, error) {
	const op = "sqlitedb.UpdateProperty"
	stmt, err := s.db.Prepare(updateProperty)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	row := stmt.QueryRow(params.Address, params.ID)

	var Property models.Property

	err = row.Scan(&Property.ID, &Property.Address)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", op, err)
	}
	return &Property, nil
}

func (s *Storage) UpdatePropertyType(ctx context.Context, params uPropertyTypeParams) error {
	const op = "sqlitedb.UpdatePropertyType"

	stmt, err := s.db.Prepare(updatePropertyType)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(ctx, params.PType, params.ID)
	if err != nil {
		if sqliteErr, ok := err.(*sqlite.Error); ok {
			code := sqliteErr.Code()
			switch code {
			case sqlite3.SQLITE_CONSTRAINT_UNIQUE:
				return storage_errors.ErrNotUniqueValue
			default:
				return sqliteErr
			}
		}
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}

func (s *Storage) UpdateService(ctx context.Context, params uServiceParams) error {
	const op = "sqlitedb.UpdateService"

	stmt, err := s.db.Prepare(updateService)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(ctx, params.Name, params.Unit, params.TypeID, params.ID)
	if err != nil {
		if sqliteErr, ok := err.(*sqlite.Error); ok {
			code := sqliteErr.Code()
			switch code {
			case sqlite3.SQLITE_CONSTRAINT_UNIQUE:
				return storage_errors.ErrNotUniqueValue
			default:
				return sqliteErr
			}
		}
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}

func (s *Storage) UpdateAccount(ctx context.Context, params uAccountparams) error {
	const op = "sqlitedb.UpdateAccount"
	stmt, err := s.db.Prepare(updateAccount)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(ctx, params.Account, params.ID)
	if err != nil {
		if sqliteErr, ok := err.(*sqlite.Error); ok {
			code := sqliteErr.Code()
			switch code {
			case sqlite3.SQLITE_CONSTRAINT_UNIQUE:
				return storage_errors.ErrNotUniqueValue
			default:
				return sqliteErr
			}
		}
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}

func (s *Storage) UpdateMeter(ctx context.Context, params uMeterParams) error {
	const op = "sqlitedb.UpdateMeter"

	stmt, err := s.db.Prepare(updateMeter)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(ctx, params.InstallDate, params.Serial, params.ID)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}

func (s *Storage) UpdateBill(ctx context.Context, params uBillParams) error {
	const op = "sqlitedb.UpdateBill"

	stmt, err := s.db.Prepare(updateBill)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()
	paid := 0
	if params.Paid {
		paid++
	}
	_, err = stmt.Exec(ctx, params.PeriodStart, params.PeriodEnd, params.Amount, paid, params.ID)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}

func (s *Storage) UpdateBillItem(ctx context.Context, params uBillItemParams) error {
	const op = "sqlitedb.UpdateBillItem"

	stmt, err := s.db.Prepare(updateBillItem)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(ctx, params.Amount, params.Rate, params.Amount*params.Rate, params.ID)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}

func (s *Storage) UpdateReading(ctx context.Context, params uReadingParams) error {
	const op = "sqlitedb.UpdatePayment"

	stmt, err := s.db.Prepare(updateReading)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(ctx, params.ReadingDate, params.Value, params.Transmitted, params.ID)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}

func (s *Storage) UpdatePayment(ctx context.Context, params uPaymentParams) error {
	const op = "sqlitedb.UpdatePayment"

	stmt, err := s.db.Prepare(updatePayment)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(ctx, params.Date, params.Amount, params.ID)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}
