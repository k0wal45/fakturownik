package api

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/k0wal45/fakturownik/internal/fa3"
	"github.com/k0wal45/fakturownik/internal/model"
	"github.com/k0wal45/fakturownik/internal/msg"
	"github.com/k0wal45/fakturownik/internal/store"
	"github.com/k0wal45/fakturownik/internal/summary"
)

func (s *Server) monthSummary(w http.ResponseWriter, r *http.Request) error {
	report, err := s.report(r)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, report)
	return nil
}

// summaryCSV jest zwykłym linkiem, więc język interfejsu dostaje w adresie, a nie w nagłówku.
func (s *Server) summaryCSV(w http.ResponseWriter, r *http.Request) error {
	report, err := s.report(r)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := report.WriteCSV(&buf, msg.Lang(r.URL.Query().Get("lang"))); err != nil {
		return err
	}
	return sendFile(w, "text/csv; charset=utf-8", "attachment", "podsumowanie-"+report.Month+".csv", buf.Bytes())
}

func (s *Server) report(r *http.Request) (summary.Report, error) {
	var none summary.Report
	month, err := s.queryMonth(r)
	if err != nil {
		return none, err
	}
	issued, err := s.store.Issued(r.Context())
	if err != nil {
		return none, err
	}
	invoices := make([]summary.Source, len(issued))
	for i, v := range issued {
		doc, err := fa3.Read(v.XML)
		if err != nil {
			return none, err
		}
		invoices[i] = summary.Source{ID: v.ID, Doc: doc}
		if v.Rate != nil && !v.Rate.Provisional {
			invoices[i].Rate = v.Rate.Rate
		}
	}
	costs, err := s.costSums(r.Context(), month)
	if err != nil {
		return none, err
	}
	report, err := summary.Compute(month, invoices, costs)
	if err != nil {
		return none, err
	}
	seller, err := s.store.Seller(r.Context())
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return none, err
	}
	report.SellerPaysVAT = seller.VatStatus == model.ActiveVAT
	return report, nil
}

func (s *Server) costSums(ctx context.Context, month time.Time) ([]summary.CostSum, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT category, SUM(amount_grosze) FROM costs WHERE date >= ? AND date < ?
		GROUP BY category ORDER BY 2 DESC, 1`, month.Format(time.DateOnly), month.AddDate(0, 1, 0).Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []summary.CostSum
	for rows.Next() {
		var c summary.CostSum
		if err := rows.Scan(&c.Category, &c.Grosze); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
