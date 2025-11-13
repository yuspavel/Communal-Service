package models

import (
	"database/sql"
	"time"
)

type Customer struct {
	ID         uint       `json:"id"`
	Name       string     `json:"name"`
	Phone      string     `json:"phone"`
	Properties []Property `json:"properties"`
	Bills      []Bill     `json:"bills"`
}

type Property struct {
	ID         uint          `json:"id"`
	Address    string        `json:"address"`
	CustomerID uint          `json:"customer_id"`
	TypeID     uint          `json:"type_id"`
	Type       *PropertyType `json:"type"`
	Meters     []Meter       `json:"meters"`
	Bills      []Bill        `json:"bills"`
}

type PropertyType struct {
	ID    uint   `json:"id"`
	PType string `json:"ptype"`
}

type Service struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Unit string `json:"unit"`
}

type ServiceType struct {
	ID   uint   `json:"id"`
	Type string `json:"type"`
	Code string `json:"code"`
}

type Account struct {
	ID         uint  `json:"id"`
	Account    int64 `json:"account"`
	ServiceID  uint  `json:"service_id"`
	CustomerID uint  `json:"customer_id"`
}

type Meter struct {
	ID          uint          `json:"id"`
	ServiceID   uint          `json:"service_id"`
	Service     *Service      `json:"service"`
	PropertyID  uint          `json:"property_id"`
	Property    *Property     `json:"property"`
	InstallDate sql.NullInt64 `json:"install_date"`
	Serial      string        `json:"serial"`
}

type Bill struct {
	ID          uint      `json:"id"`
	CustomerID  uint      `json:"customer_id"`
	Customer    *Customer `json:"customer"`
	PropertyID  uint      `json:"property_id"`
	Property    *Property `json:"property"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
	Amount      float64   `json:"amount"`
	Paid        bool      `json:"paid"`
}

type BillItem struct {
	ID        uint     `json:"id"`
	BillID    uint     `json:"bill_id"`
	Bill      *Bill    `json:"bill"`
	ServiceID uint     `json:"service_id"`
	Service   *Service `json:"service"`
	Amount    float64  `json:"amount"`
	Rate      float64  `json:"rate"`
	Sum       float64  `json:"sum"`
}

type Reading struct {
	ID          uint      `json:"id"`
	MeterID     uint      `json:"meter_id"`
	ReadingDate time.Time `json:"reading_date"`
	Value       int       `json:"value"`
	Transmitted bool      `json:"transmitted"`
}

type Payment struct {
	ID        uint      `json:"id"`
	ServiceID uint      `json:"service_id"`
	Service   *Service  `json:"service"`
	BillID    uint      `json:"bill_id"`
	Bill      *Bill     `json:"bill"`
	Date      time.Time `json:"date"`
	Amount    float64   `json:"amount"`
}
