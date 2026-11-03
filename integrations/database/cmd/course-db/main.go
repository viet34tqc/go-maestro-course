package main

import (
	"context"
	"encoding/json"
	course "example.com/go-maestro/database"
	"fmt"
	"os"
	"time"
)

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db, err := course.Open(ctx, os.Getenv("COURSE_DATABASE_DSN"))
	if err != nil {
		return err
	}
	defer db.Close()
	if len(os.Args) != 2 {
		return fmt.Errorf("usage: course-db migrate|seed|query|write|down")
	}
	switch os.Args[1] {
	case "migrate":
		return course.Migrate(ctx, db)
	case "seed":
		_, err = db.ExecContext(ctx, `INSERT INTO course_tenants(tenant_id,display_name) VALUES('demo','Demo') ON CONFLICT DO NOTHING; INSERT INTO course_devices(tenant_id,id,name) VALUES('demo',1,'router'),('demo',2,'switch') ON CONFLICT DO NOTHING`)
		return err
	case "query":
		rows, err := course.List(ctx, db, "demo", 0, 10)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(rows)
	case "write":
		result, err := course.Apply(ctx, db, course.Write{Tenant: "demo", Key: "demo-op-1", Payload: "enabled", Expected: 0})
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(result)
	case "down":
		p, err := course.Provider(db)
		if err != nil {
			return err
		}
		_, err = p.DownTo(ctx, 0)
		return err
	default:
		return fmt.Errorf("unknown command")
	}
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
