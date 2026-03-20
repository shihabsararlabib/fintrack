# FinTrack — Personal Finance Dashboard

A full-stack personal finance tracker with a Go backend and vanilla JavaScript frontend. Zero external database dependencies — data is stored in a local JSON file.

## Features

- 📊 **Dashboard** — Income, expenses, net balance, and savings rate at a glance
- 📈 **Analytics** — Spending by category (donut chart) and 6-month trend (bar chart)
- 💰 **Budgets** — Set monthly budgets per category with progress bars
- 📄 **CSV Import** — Drag-and-drop CSV file import for bulk transactions
- 🌙 **Dark Mode** — Premium dark-mode UI with glassmorphism and micro-animations

## Tech Stack

| Layer    | Technology                 |
|----------|----------------------------|
| Backend  | Go (stdlib `net/http`)     |
| Frontend | Vanilla JS (ES Modules)    |
| Styling  | Vanilla CSS                |
| Storage  | JSON file (zero deps)      |
| Charts   | HTML5 Canvas (no library)  |

## Project Structure

```
fintrack/
├── main.go                        # Entry point
├── internal/
│   ├── config/config.go           # App configuration
│   ├── models/models.go           # Data models
│   ├── db/
│   │   ├── db.go                  # Core DB (JSON file store)
│   │   ├── transactions.go        # Transaction CRUD
│   │   ├── budgets.go             # Budget operations
│   │   └── analytics.go           # Summary, trends, breakdowns
│   └── api/
│       ├── handlers.go            # Server + route registration
│       ├── middleware.go           # CORS + request logging
│       ├── transactions.go        # Transaction endpoints
│       ├── analytics.go           # Analytics endpoints
│       ├── budgets.go             # Budget endpoints
│       └── csv_import.go          # CSV import + categories
└── static/
    ├── index.html                 # Single-page dashboard
    ├── style.css                  # Dark-mode design system
    └── js/
        ├── app.js                 # Entry point (ES module)
        ├── state.js               # Application state
        ├── api.js                 # Fetch helpers + formatting
        ├── charts.js              # Canvas chart rendering
        ├── ui.js                  # DOM rendering + data loading
        └── events.js              # Event handlers
```

## Getting Started

### Prerequisites

- [Go 1.21+](https://go.dev/dl/)

### Run

```bash
go run .
```

Open [http://localhost:8080](http://localhost:8080) in your browser.

### Configuration

| Environment Variable | Default        | Description          |
|----------------------|----------------|----------------------|
| `FINTRACK_DB`        | `fintrack.db`  | Path to JSON data file |
| `FINTRACK_ADDR`      | `:8080`        | Server listen address  |

### API Endpoints

| Method | Endpoint                     | Description                  |
|--------|------------------------------|------------------------------|
| GET    | `/api/transactions?month=`   | List transactions for month  |
| POST   | `/api/transactions`          | Create transaction           |
| DELETE | `/api/transactions/:id`      | Delete transaction           |
| GET    | `/api/categories`            | List all categories          |
| GET    | `/api/analytics/summary`     | Monthly summary stats        |
| GET    | `/api/analytics/by-category` | Spending breakdown           |
| GET    | `/api/analytics/trend`       | 6-month income/expense trend |
| GET    | `/api/budgets?month=`        | List budgets for month       |
| POST   | `/api/budgets`               | Create/update budget         |
| POST   | `/api/import/csv`            | Import CSV transactions      |

## License

MIT
