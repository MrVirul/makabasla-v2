package invoice

import (
	"bytes"
	"fmt"
	"html/template"
	"math"
	"strings"
	"time"

	"github.com/makabas/billing-service/internal/models"
)

// DocumentData carries all values needed to render either a standalone
// Makabasla letterhead or a vehicle billing statement / invoice.
type DocumentData struct {
	Date           string
	Recipient      string
	Subject        string
	Signatory      string
	IsBilling      bool
	VehicleID      uint
	PlateNumber    string
	Expenses       []models.Expense
	Advances       []models.Advance
	TotalExpenses  float64
	TotalAdvances  float64
	BalanceDue     float64
	LogoURL        string
}

// Renderer compiles and renders print-ready Makabasla HTML documents.
type Renderer struct {
	tmpl *template.Template
}

// NewRenderer builds a new HTML invoice and letterhead renderer.
func NewRenderer() (*Renderer, error) {
	funcMap := template.FuncMap{
		"money": formatCurrency,
		"add":   func(a, b int) int { return a + b },
	}
	t, err := template.New("letterhead").Funcs(funcMap).Parse(letterheadTemplateHTML)
	if err != nil {
		return nil, fmt.Errorf("parse letterhead template: %w", err)
	}
	return &Renderer{tmpl: t}, nil
}

// RenderLetterhead produces an editable, printable blank letterhead HTML page.
func (r *Renderer) RenderLetterhead(now time.Time) (string, error) {
	data := DocumentData{
		Date:      now.Format("2 January 2006"),
		Recipient: "Valued Client / Partner",
		Subject:   "Official Correspondence",
		Signatory: "Authorized Signatory",
		IsBilling: false,
		LogoURL:   "/home/common/letterheadlogo.png",
	}
	return r.render(data)
}

// RenderInvoice produces a printable billing statement for the given vehicle billing.
func (r *Renderer) RenderInvoice(billing *models.Billing, plateNumber string, now time.Time) (string, error) {
	if billing == nil {
		return "", fmt.Errorf("billing record is nil")
	}
	subject := fmt.Sprintf("Vehicle Service Statement — Vehicle #%d", billing.VehicleID)
	if strings.TrimSpace(plateNumber) != "" {
		subject = fmt.Sprintf("Vehicle Service Statement — %s", strings.TrimSpace(plateNumber))
	}
	data := DocumentData{
		Date:          now.Format("2 January 2006"),
		Recipient:     "Vehicle Owner",
		Subject:       subject,
		Signatory:     "Accounts & Operations, Makabasla",
		IsBilling:     true,
		VehicleID:     billing.VehicleID,
		PlateNumber:   strings.TrimSpace(plateNumber),
		Expenses:      billing.Expenses,
		Advances:      billing.Advances,
		TotalExpenses: billing.TotalExpenses,
		TotalAdvances: billing.TotalAdvances,
		BalanceDue:    billing.BalanceDue,
		LogoURL:       "/home/common/letterheadlogo.png",
	}
	return r.render(data)
}

func (r *Renderer) render(data DocumentData) (string, error) {
	var buf bytes.Buffer
	if err := r.tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute letterhead template: %w", err)
	}
	return buf.String(), nil
}

func formatCurrency(amount float64) string {
	neg := amount < 0
	abs := math.Abs(amount)
	whole := int64(abs)
	cents := int64(math.Round((abs - float64(whole)) * 100))
	if cents == 100 {
		whole++
		cents = 0
	}
	s := fmt.Sprintf("%d", whole)
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	formatted := fmt.Sprintf("LKR %s.%02d", strings.Join(parts, ","), cents)
	if neg {
		return "-" + formatted
	}
	return formatted
}

const letterheadTemplateHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>{{.Subject}} — Makabasla 4x4</title>
  <style>
    :root {
      --amber: #E8960C;
      --amber-light: #FDF3DC;
      --black: #111111;
      --ink: #1E1E1E;
      --muted: #6B6B6B;
      --rule: #D8D4CC;
      --page: #FFFFFF;
      --bg: #0B0B0B;
    }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      padding: 24px 16px 48px;
      background: var(--bg);
      color: var(--ink);
      font-family: 'Inter', -apple-system, BlinkMacSystemFont, 'Helvetica Neue', Arial, sans-serif;
      -webkit-font-smoothing: antialiased;
    }
    .toolbar {
      max-width: 210mm;
      margin: 0 auto 16px;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      color: #D1D0C5;
      font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
      font-size: 11px;
      text-transform: uppercase;
      letter-spacing: 0.12em;
    }
    .toolbar button {
      background: #1A1A1A;
      color: #F5A623;
      border: 1px solid rgba(245, 166, 35, 0.35);
      padding: 8px 16px;
      border-radius: 3px;
      cursor: pointer;
      font: inherit;
      letter-spacing: 0.15em;
    }
    .toolbar button:hover { background: #F5A623; color: #111; }
    .page {
      width: 210mm;
      min-height: 297mm;
      margin: 0 auto;
      background: var(--page);
      padding: 18mm 18mm 16mm;
      box-shadow: 0 24px 60px rgba(0,0,0,0.45);
      display: flex;
      flex-direction: column;
      position: relative;
    }
    .accent-bar {
      position: absolute;
      top: 0; left: 0; right: 0;
      height: 5px;
      background: var(--amber);
    }
    .header {
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      border-bottom: 1.5px solid var(--black);
      padding-bottom: 16px;
      margin-bottom: 22px;
    }
    .brand-title {
      font-size: 26px;
      font-weight: 800;
      letter-spacing: 0.14em;
      color: var(--black);
      margin: 0;
    }
    .brand-sub {
      font-size: 10px;
      text-transform: uppercase;
      letter-spacing: 0.22em;
      color: var(--amber);
      margin-top: 4px;
      font-weight: 700;
    }
    .contact {
      text-align: right;
      font-size: 11px;
      line-height: 1.6;
      color: var(--muted);
    }
    .meta-grid {
      display: grid;
      grid-template-columns: 1fr auto;
      gap: 16px;
      margin-bottom: 20px;
      font-size: 13px;
    }
    .label {
      font-size: 10px;
      text-transform: uppercase;
      letter-spacing: 0.18em;
      color: var(--muted);
      margin-bottom: 4px;
    }
    .editable {
      outline: none;
      border-bottom: 1px dashed transparent;
      padding: 2px 0;
    }
    .editable:focus {
      border-bottom-color: var(--amber);
      background: var(--amber-light);
    }
    .subject {
      font-size: 17px;
      font-weight: 700;
      color: var(--black);
      margin: 8px 0 18px;
      padding-left: 10px;
      border-left: 3px solid var(--amber);
    }
    table {
      width: 100%;
      border-collapse: collapse;
      margin: 12px 0 20px;
      font-size: 12.5px;
    }
    th {
      text-align: left;
      font-size: 10px;
      text-transform: uppercase;
      letter-spacing: 0.15em;
      color: var(--muted);
      border-bottom: 1.5px solid var(--black);
      padding: 8px 6px;
    }
    td {
      padding: 8px 6px;
      border-bottom: 1px solid var(--rule);
    }
    .num { text-align: right; font-variant-numeric: tabular-nums; }
    .summary {
      margin-left: auto;
      width: 280px;
      border-top: 1.5px solid var(--black);
      padding-top: 10px;
      font-size: 13px;
    }
    .summary-row {
      display: flex;
      justify-content: space-between;
      padding: 4px 0;
    }
    .summary-row.balance {
      margin-top: 6px;
      padding: 8px 10px;
      background: var(--amber-light);
      border-left: 3px solid var(--amber);
      font-weight: 700;
      color: var(--black);
    }
    .letter-body {
      min-height: 110mm;
      font-size: 13.5px;
      line-height: 1.75;
      white-space: pre-wrap;
    }
    .footer {
      margin-top: auto;
      padding-top: 24px;
      border-top: 1px solid var(--rule);
      display: flex;
      justify-content: space-between;
      align-items: flex-end;
      font-size: 11px;
      color: var(--muted);
    }
    .sig-line {
      width: 200px;
      border-top: 1px solid var(--black);
      padding-top: 6px;
      color: var(--black);
      font-weight: 600;
      font-size: 12px;
    }
    @media print {
      body { background: #FFF; padding: 0; }
      .toolbar { display: none !important; }
      .page { box-shadow: none; margin: 0; width: 100%; min-height: auto; }
      .editable:focus { background: transparent; border-bottom-color: transparent; }
    }
  </style>
</head>
<body>
  <div class="toolbar">
    <span>Makabasla Document Engine · Click any field to edit before printing</span>
    <button type="button" onclick="window.print()">Print / Save PDF</button>
  </div>

  <main class="page">
    <div class="accent-bar"></div>
    <header class="header">
      <div>
        <h1 class="brand-title">MAKABASLA</h1>
        <div class="brand-sub">4x4 Fabrication · Overland · Service Center</div>
      </div>
      <div class="contact">
        <div>No. 245, Kandy Road, Kadawatha, Sri Lanka</div>
        <div>+94 77 221 5243 · info@makabasla.com</div>
        <div>www.makabasla.com</div>
      </div>
    </header>

    <section class="meta-grid">
      <div>
        <div class="label">Prepared For</div>
        <div class="editable" contenteditable="true">{{.Recipient}}</div>
        {{if .PlateNumber}}
        <div class="label" style="margin-top:8px;">Vehicle Plate</div>
        <div><strong>{{.PlateNumber}}</strong></div>
        {{end}}
      </div>
      <div style="text-align:right;">
        <div class="label">Date</div>
        <div class="editable" contenteditable="true">{{.Date}}</div>
        {{if .IsBilling}}
        <div class="label" style="margin-top:8px;">Reference</div>
        <div>INV-V{{.VehicleID}}</div>
        {{end}}
      </div>
    </section>

    <div class="subject editable" contenteditable="true">{{.Subject}}</div>

    {{if .IsBilling}}
    <div class="label">Itemized Expenses &amp; Labor</div>
    <table>
      <thead>
        <tr>
          <th style="width:44px;">#</th>
          <th style="width:110px;">Date</th>
          <th>Description</th>
          <th class="num" style="width:150px;">Amount</th>
        </tr>
      </thead>
      <tbody>
        {{if .Expenses}}
          {{range $i, $e := .Expenses}}
          <tr>
            <td>{{add $i 1}}</td>
            <td>{{$e.Date}}</td>
            <td>{{$e.Description}}</td>
            <td class="num">{{money $e.Amount}}</td>
          </tr>
          {{end}}
        {{else}}
          <tr><td colspan="4" style="color:#6B6B6B;font-style:italic;">No expenses recorded.</td></tr>
        {{end}}
      </tbody>
    </table>

    <div class="label">Advance Payments Received</div>
    <table>
      <thead>
        <tr>
          <th style="width:44px;">#</th>
          <th style="width:110px;">Date</th>
          <th>Description</th>
          <th class="num" style="width:150px;">Amount</th>
        </tr>
      </thead>
      <tbody>
        {{if .Advances}}
          {{range $i, $a := .Advances}}
          <tr>
            <td>{{add $i 1}}</td>
            <td>{{$a.Date}}</td>
            <td>{{$a.Description}}</td>
            <td class="num">{{money $a.Amount}}</td>
          </tr>
          {{end}}
        {{else}}
          <tr><td colspan="4" style="color:#6B6B6B;font-style:italic;">No advance payments recorded.</td></tr>
        {{end}}
      </tbody>
    </table>

    <section class="summary">
      <div class="summary-row">
        <span>Total Expenses</span>
        <span>{{money .TotalExpenses}}</span>
      </div>
      <div class="summary-row">
        <span>Total Advances</span>
        <span>{{money .TotalAdvances}}</span>
      </div>
      <div class="summary-row balance">
        <span>Balance Due</span>
        <span>{{money .BalanceDue}}</span>
      </div>
    </section>
    {{else}}
    <div class="letter-body editable" contenteditable="true">Dear Sir / Madam,

Type your official Makabasla correspondence here. All fields on this letterhead can be edited inline and printed directly as an A4 PDF document.

Thank you for choosing Makabasla.</div>
    {{end}}

    <footer class="footer">
      <div>
        <div>Makabasla Garage Management System</div>
        <div>Generated by Billing Document Service</div>
      </div>
      <div class="sig-line editable" contenteditable="true">{{.Signatory}}</div>
    </footer>
  </main>
</body>
</html>
`
