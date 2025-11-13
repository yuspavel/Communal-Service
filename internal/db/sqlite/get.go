package sqlitedb

import (
	"communal-service/internal/db/sqlite/storage_errors"
	"context"
	"fmt"
	"time"
)

const bills = "select c.name,a.account,s.name,b.period_start,b.period_end,b.amount,st.code from account a inner join customer c on a.customer_id = c.id inner join service s on a.service_id=s.id inner join bill b on b.customer_id = c.id inner join servicetype st on s.type_id=st.id where account=?;"
const payments = "select c.name,a.account,s.name,p.date,p.amount,st.code from customer c inner join account a on a.customer_id=c.id inner join bill b on b.customer_id = b.id inner join payment p on p.bill_id=b.id inner join service s on a.service_id=s.id inner join servicetype st on s.type_id = st.id where a.account = ?;"
const readings = "select p.address, m.serial,m.install_date,r.reading_date,r.value,r.transmitted,st.code from property p inner join meter m on m.property_id = p.id inner join reading r on r.meter_id = m.id inner join service s on m.service_id = s.id inner join account a on a.service_id = a.id inner join servicetype st on s.type_id=st.id where a.account=?;"

type bill struct {
	Customer    string    `json:"customer"`
	Account     int       `json:"account"`
	Service     string    `json:"service"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
	Amount      float64   `json:"amount"`
	ServiceCode string    `json:"service_code"`
}

func (s *Storage) GetBill(ctx context.Context, account int) ([]bill, error) {
	const op = "sqlitedb.GetBill"

	stmt, err := s.db.Prepare(bills)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	var bills []bill

	rows, err := stmt.Query(account)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", op, err)
	}

	for rows.Next() {
		var res bill

		err := rows.Scan(&res.Customer, &res.Account, &res.Service, &res.PeriodStart, &res.PeriodEnd, &res.Amount, &res.ServiceCode)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", op, err)
		}
		bills = append(bills, res)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %v", op, err)
	}
	//Проверяем, что цикл rows.Next() выполнился хотя бы один раз. Эта проверка необходима,
	//так как в самом цикле отловить ошибку sql no rows невозможно, т.к. если Rows пустой, то цикл и не выполнится.
	if len(bills) == 0 {
		return nil, storage_errors.ErrNoRows
	}

	return bills, nil
}

type payment struct {
	Customer    string    `json:"customer"`
	Account     int       `json:"account"`
	Service     string    `json:"service"`
	PaymentDay  time.Time `json:"payment_date"`
	Amount      float64   `json:"amount"`
	ServiceType string    `json:"service_code"`
}

func (s *Storage) GetPayment(ctx context.Context, account int) ([]payment, error) {
	const op = "sqlitedb.GetPayment"

	stmt, err := s.db.Prepare(payments)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	rows, err := stmt.Query(account)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", op, err)
	}

	var payments []payment

	for rows.Next() {
		var p payment

		err := rows.Scan(&p.Customer, &p.Account, &p.Service, &p.PaymentDay, &p.Amount, &p.ServiceType)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", op, err)
		}
		payments = append(payments, p)
	}
	if len(payments) == 0 {
		return nil, storage_errors.ErrNoRows
	}
	return payments, nil
}

type reading struct {
	Address     string    `json:"address"`
	Serial      string    `json:"serial"`
	InstallDate time.Time `json:"install_date"`
	ReadingDate time.Time `json:"reading_date"`
	Value       int       `json:"value"`
	Transmitted bool      `json:"transmitted"`
	ServiceType string    `json:"service_type"`
}

func (s *Storage) GetReading(ctx context.Context, account int) ([]reading, error) {
	const op = "sqlitedb.GetReading"

	stmt, err := s.db.Prepare(readings)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	rows, err := stmt.Query(account)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", op, err)
	}

	var readings []reading

	for rows.Next() {
		var r reading

		err := rows.Scan(&r.Address, &r.Serial, &r.InstallDate, &r.ReadingDate, &r.Value, &r.Transmitted, &r.ServiceType)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", op, err)
		}
		readings = append(readings, r)
	}

	if len(readings) == 0 {
		return nil, storage_errors.ErrNoRows
	}
	return readings, nil
}
