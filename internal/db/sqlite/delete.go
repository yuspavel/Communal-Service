package sqlitedb

import (
	"communal-service/internal/middleware/utils"
	"context"
	"fmt"
)

const deleteCustomer = "delete from Customer where id=?"
const deleteProperty = "delete from Property where id=?"
const deletePropertyItem = "delete from PropertyItem where id=?"
const deleteService = "delete from Service where id=?"
const deleteAccount = "delete from Account where id=?"
const deleteMeter = "delete from Meter where id=?"
const deleteBill = "delete from Bill where id=?"
const deleteBillItem = "delete from BillItem where id=?"
const deleteReading = "delete from Reading where id=?"
const deletePayment = "delete from Payment where id=?"

func (s *Storage) DeleteCustomer(ctx context.Context, id uint) error {
	const op = "sqlitedb.DeleteCustomer"
	stmt, err := s.db.Prepare(deleteCustomer)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(id)
	if err != nil {
		_, err := utils.WrapSQLError(err)
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}
func (s *Storage) DeleteProperty(ctx context.Context, id uint) error {
	const op = "sqlitedb.Delete"
	stmt, err := s.db.Prepare(deleteProperty)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()
	_, err = stmt.Exec(id)
	if err != nil {
		_, err := utils.WrapSQLError(err)
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}
func (s *Storage) DeletePropertyItem(ctx context.Context, id uint) error {
	const op = "sqlitedb.Delete"
	stmt, err := s.db.Prepare(deletePropertyItem)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()
	_, err = stmt.Exec(id)
	if err != nil {
		_, err := utils.WrapSQLError(err)
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}
func (s *Storage) DeleteService(ctx context.Context, id uint) error {
	const op = "sqlitedb.Delete"
	stmt, err := s.db.Prepare(deleteService)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()
	_, err = stmt.Exec(id)
	if err != nil {
		_, err := utils.WrapSQLError(err)
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}
func (s *Storage) DeleteAccount(ctx, id uint) error {
	const op = "sqlitedb.DeleteAccount"
	stmt, err := s.db.Prepare(deleteAccount)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()
	_, err = stmt.Exec(id)
	if err != nil {
		_, err := utils.WrapSQLError(err)
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}
func (s *Storage) DeleteMeter(ctx context.Context, id uint) error {
	const op = "sqlitedb.Delete"
	stmt, err := s.db.Prepare(deleteMeter)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()
	_, err = stmt.Exec(id)
	if err != nil {
		_, err := utils.WrapSQLError(err)
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}
func (s *Storage) DeleteBill(ctx context.Context, id uint) error {
	const op = "sqlitedb.Delete"
	stmt, err := s.db.Prepare(deleteBill)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()
	_, err = stmt.Exec(id)
	if err != nil {
		_, err := utils.WrapSQLError(err)
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}
func (s *Storage) DeleteBillItem(ctx context.Context, id uint) error {
	const op = "sqlitedb.Delete"
	stmt, err := s.db.Prepare(deleteBillItem)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()
	_, err = stmt.Exec(id)
	if err != nil {
		_, err := utils.WrapSQLError(err)
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}
func (s *Storage) DeleteReading(ctx context.Context, id uint) error {
	const op = "sqlitedb.Delete"
	stmt, err := s.db.Prepare(deleteReading)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()
	_, err = stmt.Exec(id)
	if err != nil {
		_, err := utils.WrapSQLError(err)
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}
func (s *Storage) DeletePayment(ctx context.Context, id uint) error {
	const op = "sqlitedb.Delete"
	stmt, err := s.db.Prepare(deletePayment)
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	defer stmt.Close()
	_, err = stmt.Exec(id)
	if err != nil {
		_, err := utils.WrapSQLError(err)
		return fmt.Errorf("%s: %v", op, err)
	}
	return nil
}
