package main

import (
	"database/sql"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/ironpark/ggfx"
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/examples/internal/offscreen"
	"github.com/ironpark/ggui/ui/theme"
)

type clientRender struct {
	directory, path string
}

func (r *clientRender) render() error {
	now := time.Unix(100, 0)
	restore := ggui.SetClock(func() time.Time { return now })
	defer restore()
	for _, width := range []int{1280, 1000} {
		m := newModel()
		m.Dark = ggui.State(false)
		activeTheme := ggui.Map(m.Dark, clientTheme)
		p := ggui.ProbeBuilder(func() ggui.Widget {
			return ggui.Provide(ggui.ReducedMotionKey, true, theme.Provide(activeTheme, build(m)))
		}, ggui.Sz(float64(width), 900))
		save := func(name string) error {
			p.Frame()
			now = now.Add(time.Second)
			p.Frame()
			img := ggfx.NewImage(width, 900)
			defer img.Deallocate()
			img.Fill(p.Read(activeTheme).Bg)
			p.Draw(img)
			f, err := os.Create(filepath.Join(r.directory, fmt.Sprintf("%d-%s.png", width, name)))
			if err != nil {
				return err
			}
			err = png.Encode(f, img)
			closeErr := f.Close()
			if err != nil {
				return err
			}
			return closeErr
		}
		for _, name := range []string{"welcome", "data", "filters", "structure", "query", "edit", "insert", "dark", "dark-welcome"} {
			switch name {
			case "data":
				m.open(r.path)
				m.selectTable("products")
			case "filters":
				p.Set(m.FilterOpen, true)
			case "dark-welcome":
				p.Set(m.Connected, false)
				p.Set(m.Path, "")
				p.Set(m.Status, "Open a SQLite database to get started.")
			case "structure":
				p.Set(m.FilterOpen, false)
				p.Set(m.Tab, 1)
			case "query":
				p.Set(m.SQL, "SELECT category, count(*) AS products, round(avg(price),2) AS avg_price FROM products GROUP BY category")
				m.execute()
			case "edit":
				p.Set(m.Tab, 0)
				m.browse()
				m.selectRow(1, true)
				m.edit()
			case "insert":
				p.Set(m.Editing, false)
				m.add()
			case "dark":
				p.Set(m.Adding, false)
				p.Set(m.Dark, true)
			}
			if err := save(name); err != nil {
				p.Close()
				m.close()
				return err
			}
		}
		p.Close()
		m.close()
	}
	return nil
}
func renderClient(directory string) error {
	if err := os.MkdirAll(directory, 0755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "ggui-sqlite-preview-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	path := filepath.Join(tmp, "preview.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	_, err = db.Exec(`CREATE TABLE products(id INTEGER PRIMARY KEY,name TEXT NOT NULL,category TEXT NOT NULL,price REAL NOT NULL DEFAULT 0,stock INTEGER DEFAULT 0,notes TEXT); INSERT INTO products VALUES(1,'Mechanical keyboard','Accessories',129,42,'Hot-swappable switches'),(2,'Studio monitor','Displays',449,12,NULL),(3,'USB-C dock','Accessories',89,65,'Dual display support'),(4,'Desk lamp','Workspace',59.5,31,'Warm white'),(5,'Notebook','Stationery',12,200,NULL),(6,'Wireless mouse','Accessories',79,54,'Rechargeable'); CREATE TABLE orders(id INTEGER PRIMARY KEY,product_id INTEGER REFERENCES products(id),quantity INTEGER NOT NULL); CREATE VIEW low_stock AS SELECT * FROM products WHERE stock<20;`)
	db.Close()
	if err != nil {
		return err
	}
	r := &clientRender{directory: directory, path: path}
	return offscreen.Run(func() (bool, error) { return true, r.render() })
}
