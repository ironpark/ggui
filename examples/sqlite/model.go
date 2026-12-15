package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/platform"
	"github.com/ironpark/ggui/ui"
)

type draftField struct {
	Name, Detail string
	Kind, Value  *ggui.StateValue[string]
}
type model struct {
	dialogs platform.FilePicker // the host's; see main
	db      *sql.DB
	opened  []*sql.DB // Workers append; adopting removes on the UI thread; close reads after Wait.
	post    func(func())
	cancel  context.CancelFunc
	workers sync.WaitGroup
	closed  bool
	current tableData

	Path, Status, Error, Table, Loaded, SQL, Schema      *ggui.StateValue[string]
	Cell, Kind, Value, Search, Filter, Sort, QueryStatus *ggui.StateValue[string]
	Objects                                              *ggui.StateValue[[]object]
	Data, QueryData                                      *ggui.StateValue[result]
	Selections                                           *ggui.StateValue[map[int]bool]
	Total, PageSize                                      *ggui.StateValue[int]
	Selected, Tab, Offset                                *ggui.StateValue[int]

	Editing, Adding, ConfirmDelete, Busy, Connected    *ggui.StateValue[bool]
	ReadOnly, Locked, Dark, Desc, Editable, Insertable *ggui.StateValue[bool]
	Draft                                              *ggui.StateValue[[]draftField]
	History                                            *ggui.StateValue[[]string]
	FilterOpen, HistoryOpen                            *ggui.StateValue[bool]
	DropHover                                          *ggui.StateValue[bool] // files are being dragged over the window
}

func newModel() *model {
	return &model{
		Path:          ggui.State(""),
		Status:        ggui.State("Open a SQLite database to get started."),
		Error:         ggui.State(""),
		Table:         ggui.State(""),
		Loaded:        ggui.State(""),
		SQL:           ggui.State("SELECT name, type FROM sqlite_schema ORDER BY name;"),
		Schema:        ggui.State(""),
		Cell:          ggui.State(""),
		Kind:          ggui.State("TEXT"),
		Value:         ggui.State(""),
		Search:        ggui.State(""),
		Filter:        ggui.State(""),
		Sort:          ggui.State(""),
		QueryStatus:   ggui.State("Run SQL to see results here."),
		Objects:       ggui.State([]object{}).WithEqual(slices.Equal),
		Data:          ggui.State(result{}),
		QueryData:     ggui.State(result{}),
		Selected:      ggui.State(0),
		Total:         ggui.State(0),
		PageSize:      ggui.State(rowLimit),
		Selections:    ggui.State(map[int]bool{}),
		Tab:           ggui.State(0),
		Offset:        ggui.State(0),
		Editing:       ggui.State(false),
		Adding:        ggui.State(false),
		ConfirmDelete: ggui.State(false),
		Busy:          ggui.State(false),
		Connected:     ggui.State(false),
		DropHover:     ggui.State(false),
		ReadOnly:      ggui.State(false),
		Locked:        ggui.State(false),
		Dark:          ggui.State(true),
		Desc:          ggui.State(false),
		Editable:      ggui.State(false),
		Insertable:    ggui.State(false),
		Draft:         ggui.State([]draftField{}),
		History:       ggui.State([]string{}),
		FilterOpen:    ggui.State(false),
		HistoryOpen:   ggui.State(false),
	}
}
func (m *model) close() {
	m.closed = true
	if m.cancel != nil {
		m.cancel()
	}
	m.workers.Wait()
	for _, db := range m.opened {
		db.Close()
	}
	if m.db != nil {
		m.db.Close()
	}
}

// Work receives immutable snapshots. Only its returned callback touches UI state.
// Tests run synchronously; the app posts completions from a worker onto the UI thread.
// An onFail runs on the UI thread after a failure is reported.
func (m *model) work(label string, fn func(context.Context) (func(), error), onFail ...func()) {
	ggui.RunAction(func(u ggui.UI) {
		if u.Peek(m.Busy) || m.closed {
			return
		}
		u.Set(m.Busy, true)
		u.Set(m.Error, "")
		u.Set(m.Status, label+"…")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		m.cancel = cancel
		perform := func() {
			done, err := fn(ctx)
			cancel()
			finish := func() {
				ggui.RunAction(func(u ggui.UI) {
					if m.closed {
						return
					}
					u.Set(m.Busy, false)
					m.cancel = nil
					if err != nil {
						u.Set(m.Error, err.Error())
						u.Set(m.Status, label+" failed")
						for _, fail := range onFail {
							fail()
						}
						return
					}
					u.Set(m.Status, label+" complete")
					if done != nil {
						done()
					}
				})
			}
			if m.post == nil {
				finish()
			} else {
				m.post(finish)
			}
		}
		if m.post == nil {
			perform()
		} else {
			m.workers.Go(perform)
		}
	})
}
func (m *model) stop() {
	ggui.RunAction(func(u ggui.UI) {
		if m.cancel != nil {
			m.cancel()
			u.Set(m.Status, "Canceling…")
		}
	})
}
func (m *model) open(path string) {
	ggui.RunAction(func(u ggui.UI) {
		if strings.TrimSpace(path) == "" {
			u.Set(m.Error, "Choose a database file.")
			return
		}
		ro := u.Peek(m.ReadOnly)
		old := m.db
		m.work("Open database", func(ctx context.Context) (func(), error) {
			db, os, err := openMode(path, ro)
			if err != nil {
				return nil, err
			}
			m.opened = append(m.opened, db)
			// Adopt on the UI thread; shutdown closes connections even if this callback is never delivered.
			return func() {
				ggui.RunAction(func(u ggui.UI) {
					if old != nil {
						old.Close()
					}
					m.db = db
					m.opened = slices.DeleteFunc(m.opened, func(d *sql.DB) bool { return d == db })
					u.Set(m.Path, path)
					u.Set(m.Editing, false)
					u.Set(m.Adding, false)
					u.Set(m.ConfirmDelete, false)
					u.Set(m.HistoryOpen, false)
					u.Set(m.FilterOpen, false)
					u.Set(m.Filter, "")
					u.Set(m.Sort, "")
					u.Set(m.Desc, false)
					u.Set(m.Draft, nil)
					u.Set(m.QueryStatus, "Run SQL to see results here.")
					u.Set(m.Locked, ro)
					u.Set(m.Connected, true)
					u.Set(m.Objects, os)
					u.Set(m.Table, "")
					u.Set(m.Loaded, "")
					m.current = tableData{}
					u.Set(m.Data, result{})
					u.Set(m.QueryData, result{})
					u.Set(m.Schema, "")
					u.Set(m.Offset, 0)
					u.Set(m.Total, 0)
					m.clearSelection()
					u.Set(m.Editable, false)
					u.Set(m.Insertable, false)
					u.Set(m.History, nil)
					u.Set(m.Search, "")
					u.Set(m.Tab, 0)
					u.Set(m.Status, "Opened "+filepath.Base(path))
					if len(os) > 0 {
						m.selectTable(os[0].Name)
					}
				})
			}, nil
		})
	})
}

// acceptDrop opens the original file so SQLite keeps its WAL and journal next
// to the database. Never copy a dropped file into a temporary database.
func (m *model) acceptDrop(ev ggui.DropEvent) {
	ggui.RunAction(func(u ggui.UI) {
		if u.Peek(m.Busy) {
			u.Set(m.Error, "An operation is running. Wait or cancel it, then drop the database again.")
			return
		}
		if u.Peek(m.Editing) || u.Peek(m.Adding) || u.Peek(m.ConfirmDelete) {
			u.Set(m.Error, "Finish or cancel the row editor before opening another database.")
			return
		}
		if len(ev.Files) != 1 {
			u.Set(m.Error, "Drop one SQLite database file at a time.")
			return
		}
		f := ev.Files[0]
		if f.Dir {
			u.Set(m.Error, "Drop a SQLite database file, not a folder.")
			return
		}
		if f.Path == "" {
			u.Set(m.Error, "This drop has no local path. Use Open database to choose the original file.")
			return
		}
		m.open(f.Path)
	})
}

func (m *model) queryTable() {
	ggui.RunAction(func(u ggui.UI) {
		if u.Peek(m.Loaded) == "" || u.Peek(m.Busy) {
			return
		}
		u.Set(m.SQL, "SELECT * FROM "+quote(u.Peek(m.Loaded))+" LIMIT 500;")
		u.Set(m.Tab, 2)
	})
}

func (m *model) choose() {
	ggui.RunAction(func(u ggui.UI) {
		if u.Peek(m.Busy) {
			return
		}
		path, err := m.dialogs.OpenFile(platform.FileDialog{Title: "Open SQLite database", Filters: []platform.FileFilter{
			{Name: "SQLite databases", Extensions: []string{"db", "sqlite", "sqlite3", "db3"}},
			{Name: "All files"},
		}})
		if errors.Is(err, platform.ErrCanceled) {
			return
		}
		if err != nil {
			u.Set(m.Error, err.Error())
			return
		}
		m.open(path)
	})
}
func (m *model) selectTable(name string) {
	ggui.RunAction(func(u ggui.UI) {
		if u.Peek(m.Busy) {
			return
		}
		u.Set(m.Table, name)
		u.Set(m.Filter, "")
		u.Set(m.Sort, "")
		u.Set(m.Desc, false)
		u.Set(m.Tab, 0)
		m.browsePage(0)
	})
}
func (m *model) browse() { ggui.RunAction(func(u ggui.UI) { m.browsePage(u.Peek(m.Offset)) }) }
func (m *model) browsePage(offset int) {
	ggui.RunAction(func(u ggui.UI) { m.browseSizedPage(offset, u.Peek(m.PageSize)) })
}
func (m *model) browseSizedPage(offset, size int) {
	ggui.RunAction(func(u ggui.UI) {
		if m.db == nil || u.Peek(m.Busy) {
			return
		}
		name := u.Peek(m.Table)
		opts := browseOptions{Offset: offset, PageSize: size, Filter: u.Peek(m.Filter), Sort: u.Peek(m.Sort), Desc: u.Peek(m.Desc)}
		db := m.db
		u.Set(m.Editable, false)
		u.Set(m.Insertable, false)
		m.work("Load data", func(ctx context.Context) (func(), error) {
			os, err := objects(ctx, db)
			if err != nil {
				return nil, err
			}
			i := slices.IndexFunc(os, func(o object) bool { return o.Name == name })
			if i < 0 {
				return nil, fmt.Errorf("table or view no longer exists; reopen the database to refresh the catalog")
			}
			o := os[i]
			data, err := loadPage(ctx, db, o, opts)
			if err != nil {
				return nil, err
			}
			return func() {
				ggui.RunAction(func(u ggui.UI) {
					u.Set(m.Objects, os)
					m.current = data
					u.Set(m.Loaded, name)
					u.Set(m.PageSize, size)
					u.Set(m.Offset, data.Offset)
					u.Set(m.Total, data.Total)
					u.Set(m.Data, data.Result)
					u.Set(m.Schema, o.Schema)
					m.clearSelection()
					u.Set(m.Editable, len(data.Keys) > 0 && !u.Peek(m.Locked))
					u.Set(m.Insertable, o.Kind == "table" && !u.Peek(m.Locked))
					u.Set(m.Status, fmt.Sprintf("%s · %d rows loaded", name, len(data.Result.Rows)))
				})
			}, nil
		})
	})
}

// sortColumn orders the database query, not just the currently loaded page.
func (m *model) sortColumn(name string) {
	ggui.RunAction(func(u ggui.UI) {
		if u.Peek(m.Busy) || m.db == nil || u.Peek(m.Data).index(name) < 0 {
			return
		}
		next := ui.TableSort{Column: u.Peek(m.Sort), Descending: u.Peek(m.Desc)}.Toggle(name)
		u.Set(m.Sort, next.Column)
		u.Set(m.Desc, next.Descending)
		m.apply()
	})
}

func (m *model) apply() { m.browsePage(0) }
func (m *model) execute() {
	ggui.RunAction(func(u ggui.UI) {
		if m.db == nil || u.Peek(m.Busy) {
			return
		}
		text := strings.TrimSpace(u.Peek(m.SQL))
		if text == "" {
			u.Set(m.Error, "Enter a SQL statement.")
			return
		}
		db := m.db
		u.Set(m.Tab, 2)
		u.Set(m.QueryStatus, "Running… Previous results shown until completion.")
		started := time.Now()
		m.work("Run SQL", func(ctx context.Context) (func(), error) {
			r, n, err := runSQL(ctx, db, text)
			if err != nil {
				return nil, err
			}
			os, err := objects(ctx, db)
			if err != nil {
				return nil, err
			}
			return func() {
				ggui.RunAction(func(u ggui.UI) {
					u.Set(m.QueryData, r)
					u.Set(m.Objects, os)
					note := fmt.Sprintf("%d rows · %d changes · %s", len(r.Rows), n, time.Since(started).Round(time.Millisecond))
					if r.Limited {
						note += " · showing first 500"
					}
					u.Set(m.QueryStatus, note)
					u.Set(m.Status, "SQL completed")
					history := append([]string{text}, u.Peek(m.History)...)
					u.Set(m.History, history[:min(20, len(history))])
					u.Set(m.Editable, false)
					u.Set(m.Insertable, false)
				})
			}, nil
		}, func() {
			ggui.RunAction(ggui.SetTo(m.QueryStatus, "Failed — previous results retained."))
		})
	})
}
func (m *model) edit() {
	ggui.RunAction(func(u ggui.UI) {
		row := u.Peek(m.Selected) - 1
		if u.Peek(m.Busy) || len(u.Peek(m.Selections)) > 1 || row < 0 || row >= len(m.current.Result.Rows) {
			return
		}
		for _, c := range m.current.Columns {
			if c.Hidden == 0 {
				u.Set(m.Cell, c.Name)
				break
			}
		}
		m.loadCell()
		u.Set(m.Error, "")
		u.Set(m.Editing, true)
	})
}
func (m *model) loadCell() {
	ggui.RunAction(func(u ggui.UI) {
		row := u.Peek(m.Selected) - 1
		if row < 0 || row >= len(m.current.Result.Rows) {
			return
		}
		i := m.current.Result.index(u.Peek(m.Cell))
		if i < 0 {
			return
		}
		v := m.current.Result.Rows[row].Values[i]
		kind := "TEXT"
		switch v.(type) {
		case nil:
			kind = "NULL"
		case int64:
			kind = "INTEGER"
		case float64:
			kind = "REAL"
		case []byte:
			kind = "BLOB"
		}
		u.Set(m.Kind, kind)
		if v == nil {
			u.Set(m.Value, "")
		} else {
			u.Set(m.Value, display(v))
		}
	})
}
func (m *model) save() {
	ggui.RunAction(func(u ggui.UI) {
		if !u.Peek(m.Editable) || u.Peek(m.Busy) {
			return
		}
		value, err := parseValue(u.Peek(m.Kind), u.Peek(m.Value))
		if err != nil {
			u.Set(m.Error, err.Error())
			return
		}
		col := m.current.Result.index(u.Peek(m.Cell))
		db, t, row := m.db, m.current, u.Peek(m.Selected)-1
		m.work("Save cell", func(ctx context.Context) (func(), error) {
			if err := updateCell(ctx, db, t, row, col, value); err != nil {
				return nil, err
			}
			return func() { ggui.RunAction(func(u ggui.UI) { u.Set(m.Editing, false); m.browse() }) }, nil
		})
	})
}
func (m *model) add() {
	ggui.RunAction(func(u ggui.UI) {
		if !u.Peek(m.Insertable) {
			return
		}
		fields := []draftField{}
		for _, c := range m.current.Columns {
			if c.Hidden != 0 {
				continue
			}
			detail := c.Type
			if c.PK > 0 {
				detail += " · PK"
			}
			if c.NotNull {
				detail += " · NOT NULL"
			}
			if c.Default.Valid {
				detail += " · default " + c.Default.String
			}
			fields = append(fields, draftField{Name: c.Name, Detail: detail, Kind: ggui.State("DEFAULT"), Value: ggui.State("")})
		}
		u.Set(m.Draft, fields)
		u.Set(m.Error, "")
		u.Set(m.Adding, true)
	})
}
func (m *model) insert() {
	ggui.RunAction(func(u ggui.UI) {
		if !u.Peek(m.Insertable) {
			return
		}
		values := []inputValue{}
		for _, f := range u.Peek(m.Draft) {
			values = append(values, inputValue{Name: f.Name, Kind: u.Peek(f.Kind), Text: u.Peek(f.Value)})
		}
		db, t := m.db, m.current
		m.work("Insert row", func(ctx context.Context) (func(), error) {
			if err := insertRow(ctx, db, t, values); err != nil {
				return nil, err
			}
			return func() { ggui.RunAction(func(u ggui.UI) { u.Set(m.Adding, false); m.browse() }) }, nil
		})
	})
}
func (m *model) askDelete() {
	ggui.RunAction(func(u ggui.UI) {
		if u.Peek(m.Editable) && u.Peek(m.Selected) > 0 {
			u.Set(m.ConfirmDelete, true)
		}
	})
}
func (m *model) delete() {
	ggui.RunAction(func(u ggui.UI) {
		if !u.Peek(m.Editable) {
			return
		}
		db, t, row := m.db, m.current, u.Peek(m.Selected)-1
		m.work("Delete row", func(ctx context.Context) (func(), error) {
			if err := deleteRow(ctx, db, t, row); err != nil {
				return nil, err
			}
			return m.browse, nil
		})
	})
}
func (m *model) export(query bool) {
	ggui.RunAction(func(u ggui.UI) {
		r := u.Peek(m.Data)
		if query {
			r = u.Peek(m.QueryData)
		}
		if len(r.Columns) == 0 || u.Peek(m.Busy) {
			return
		}
		path, err := m.dialogs.SaveFile(platform.FileDialog{Title: "Export displayed rows", FileName: "results.csv"})
		if errors.Is(err, platform.ErrCanceled) {
			return
		}
		if err != nil {
			u.Set(m.Error, err.Error())
			return
		}
		m.work("Export CSV", func(context.Context) (func(), error) {
			f, err := os.Create(path)
			if err != nil {
				return nil, err
			}
			err = writeCSV(f, r)
			closeErr := f.Close()
			if err == nil {
				err = closeErr
			}
			return func() {
				ggui.RunAction(func(u ggui.UI) { u.Set(m.Status, fmt.Sprintf("Exported %d displayed rows to %s", len(r.Rows), path)) })
			}, err
		})
	})
}
