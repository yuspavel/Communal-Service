package sqlitedb

import (
	"communal-service/internal/middleware/utils"
	"context"
	"fmt"
	"time"
)

const createCustomer = `insert into Customer (name,phone) values (?,?)`
const createProperty = `insert into Property (address,customer_id,type_id) values (?,?,?)`
const createPropertyType = `insert into PropertyType (ptype) values (?)`
const createService = `insert into Service (name,unit,type_id) values (?,?,?)`
const createAccount = `insert into Account (account,service_id,customer_id) values (?,?,?)`
const createMeter = `insert into Meter (service_id,property_id,install_date,serial) values (?,?,?,?)`
const createBill = `insert into Bill (service_id,property_id,period_start,period_end,amount,paid) values (?,?,?,?,?,?)`
const createBillItem = `insert into BillItem values (bill_id,service_id,amount,rate,sum) values (?,?,?,?,?)`
const createReading = `insert into Reading (meter_id,reading_date,value,transmitted) values (?,?,?,?)`
const createPayment = `insert into Payment (service_id,bill_id,date,amount) values(?,?,?,?)`

type iCustomerParams struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}
type iPropertyParams struct {
	Address    string `json:"address"`
	CustomerID uint   `json:"customer_id"`
	TypeID     uint   `json:"type_id"`
}
type iPropertyTypeParams struct {
	Ptype string `json:"ptype"`
}
type iServiceParams struct {
	Name   string `json:"name"`
	Unit   string `json:"unit"`
	TypeID int    `json:"type_id"`
}
type iAccountParams struct {
	Account    int  `json:"account"`
	ServiceID  uint `json:"service_id"`
	CustomerID uint `json:"customer_id"`
}
type iMeterParams struct {
	ServiceID  uint      `json:"service_id"`
	PropertyID uint      `json:"property_id"`
	InstalDate time.Time `json:"install_date"`
	Serial     string    `json:"serial"`
}
type iBillParams struct {
	ServiceID   uint      `json:"service_id"`
	PropertyID  uint      `json:"property_id"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
	Amount      float64   `json:"amount"`
	Paid        bool      `json:"paid"`
}
type iBillItemParams struct {
	BillID    uint    `json:"bill_id"`
	ServiceID uint    `json:"service_id"`
	Amount    float64 `json:"amount"`
	Rate      float64 `json:"rate"`
	Sum       float64 `json:"sum"`
}
type iReadingParams struct {
	MeterID     uint      `json:"meter_id"`
	ReadingDate time.Time `json:"reading_date"`
	Value       int       `json:"value"`
	Transmitted bool      `json:"transmitted"`
}
type iPaymentParams struct {
	ServiceID uint      `json:"service_id"`
	BillID    uint      `json:"bill_id"`
	Date      time.Time `json:"date"`
	Amount    float64   `json:"amount"`
}

func (s *Storage) InsertCustomer(ctx context.Context, params iCustomerParams) (uint, error) {
	const op = "sqlitedb.InsertCustomer"
	stmt, err := s.db.Prepare(createCustomer)
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	res, err := stmt.Exec(ctx, params.Name, params.Phone)
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	return uint(id), nil
}

func (s *Storage) InsertPropery(ctx context.Context, params iPropertyParams) (uint, error) {
	const op = "sqlitedb.InsertProperty"
	stmt, err := s.db.Prepare(createProperty)
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	res, err := stmt.Exec(ctx, params.Address, params.CustomerID, params.TypeID)
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		fmt.Println(op)
		return utils.WrapSQLError(err)
	}
	return uint(id), nil
}

func (s *Storage) InsertPropertyType(ctx context.Context, params iPropertyTypeParams) (uint, error) {
	const op = "sqlitedb.InsertPropertyType"

	stmt, err := s.db.Prepare(createPropertyType)
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	res, err := stmt.Exec(ctx, params.Ptype)

	if err != nil {
		fmt.Println(op)
		return utils.WrapSQLError(err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	return uint(id), nil
}

func (s *Storage) InsertService(ctx context.Context, params iServiceParams) (uint, error) {
	const op = "sqlitedb.InsertService"

	stmt, err := s.db.Prepare(createService)
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	res, err := stmt.Exec(ctx, params.Name, params.Unit, params.TypeID)
	if err != nil {
		fmt.Println(op)
		return utils.WrapSQLError(err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	return uint(id), nil
}

func (s *Storage) InsertAccount(ctx context.Context, params iAccountParams) (uint, error) {
	const op = "sqlitedb.InsertAccount"
	stmt, err := s.db.Prepare(createAccount)
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()
	res, err := stmt.Exec(params.Account, params.ServiceID, params.CustomerID)
	if err != nil {
		fmt.Println(op)
		return utils.WrapSQLError(err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	return uint(id), nil
}

func (s *Storage) InsertMeter(ctx context.Context, params iMeterParams) (uint, error) {
	const op = "sqlitedb.InsertMeter"

	stmt, err := s.db.Prepare(createMeter)
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	res, err := stmt.Exec(ctx, params.ServiceID, params.PropertyID, params.InstalDate.Unix(), params.Serial)
	if err != nil {
		fmt.Println(op)
		return utils.WrapSQLError(err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	return uint(id), nil
}

func (s *Storage) InsertBill(ctx context.Context, params iBillParams) (uint, error) {
	const op = "sqlitedb.InsertBill"

	stmt, err := s.db.Prepare(createBill)
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()
	paid := 0
	if params.Paid {
		paid++
	}
	res, err := stmt.Exec(ctx, params.ServiceID, params.PropertyID, params.PeriodStart.Unix(), params.PeriodEnd.Unix(), paid)
	if err != nil {
		fmt.Println(op)
		return utils.WrapSQLError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	return uint(id), nil
}

func (s *Storage) InsertBillItem(ctx context.Context, params iBillItemParams) (uint, error) {
	const op = "sqlitedb.InsertBillItem"

	stmt, err := s.db.Prepare(createBillItem)
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	res, err := stmt.Exec(ctx, params.BillID, params.ServiceID, params.Amount, params.Rate, params.Amount*params.Rate)
	if err != nil {
		fmt.Println(op)
		return utils.WrapSQLError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	return uint(id), nil
}

func (s *Storage) InsertReading(ctx context.Context, params iReadingParams) (uint, error) {
	const op = "sqlitedb.InsertReading"

	stmt, err := s.db.Prepare(createReading)
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	transmitted := 0
	if params.Transmitted {
		transmitted++
	}
	res, err := stmt.Exec(ctx, params.MeterID, params.ReadingDate, params.Value, transmitted)
	if err != nil {
		fmt.Println(op)
		return utils.WrapSQLError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	return uint(id), nil
}

func (s *Storage) InsertPayment(ctx context.Context, params iPaymentParams) (uint, error) {
	const op = "sqlitedb.InsertPayment"

	stmt, err := s.db.Prepare(createPayment)
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	res, err := stmt.Exec(ctx, params.ServiceID, params.BillID, params.Date.Unix(), params.Amount)
	if err != nil {
		fmt.Println(op)
		return utils.WrapSQLError(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}
	return uint(id), nil

}
