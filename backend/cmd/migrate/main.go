package main

import (
	"context"
	"flag"
	"os"
	"time"

	database "github.com/mi991203/SchoolManagement/backend/dao"
	"github.com/sirupsen/logrus"
)

func main() {
	down := flag.Bool("down", false, "destroy all business tables (data loss)")
	flag.Parse()
	db, e := database.Open(os.Getenv("SCHOOL_DB_DSN"))
	if e != nil {
		logrus.Fatal("database configuration failed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if e = database.Migrate(ctx, db, *down); e != nil {
		logrus.Fatal(e)
	}
	logrus.Info("migration complete")
}
