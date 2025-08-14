package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	awstypes "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func main() {
	// Default: verify and prune previous month
	now := time.Now().UTC()
	prev := firstOfMonth(now).AddDate(0, -1, 0) // first day of previous month
	if err := run(prev); err != nil {
		log.Fatal(err)
	}
}

func run(month time.Time) error {
	ctx := context.Background()

	// Verify S3 landing exists for month
	bucket := mustEnv("S3_BUCKET")
	prefix := mustEnv("S3_PREFIX") // e.g., topics/dbserver1.games.transactions
	ok, err := verifyS3Month(ctx, bucket, prefix, month)
	if err != nil {
		return fmt.Errorf("verify S3: %w", err)
	}
	if !ok {
		return fmt.Errorf("no S3 objects found for %s under %s/%s", month.Format("2006-01"), bucket, prefix)
	}

	// Drop MySQL partition pYYYY_MM
	if err := dropMysqlPartition(ctx, month); err != nil {
		return fmt.Errorf("drop partition: %w", err)
	}

	// Ensure next month partition exists
	if err := ensureNextPartition(ctx, month); err != nil {
		return fmt.Errorf("ensure next: %w", err)
	}

	log.Printf("Prune OK for month %s\n", month.Format("2006_01"))
	return nil
}

func verifyS3Month(ctx context.Context, bucket, basePrefix string, month time.Time) (bool, error) {
	// S3 layout: topics/<topic>/YYYY/MM/dd/...
	year := month.Format("2006")
	mon := month.Format("01")
	// We check any day in the month by listing prefix topics/<topic>/YYYY/MM/
	p := path.Join(basePrefix, year, mon) + "/"

	client, err := newS3(ctx)
	if err != nil {
		return false, err
	}
	out, err := client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
		Bucket:  aws.String(bucket),
		Prefix:  aws.String(p),
		MaxKeys: aws.Int32(1),
	})
	if err != nil {
		return false, err
	}
	return out.KeyCount != nil && *out.KeyCount > 0, nil
}

func dropMysqlPartition(ctx context.Context, month time.Time) error {
	dsn := mustEnv("MYSQL_DSN")
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	part := "p" + month.Format("2006_01")
	stmt := fmt.Sprintf("ALTER TABLE transactions DROP PARTITION %s", part)
	log.Println(stmt)
	if _, err := db.ExecContext(ctx, stmt); err != nil {
		return err
	}
	return nil
}

func ensureNextPartition(ctx context.Context, month time.Time) error {
	// ensure following month partition exists
	next := month.AddDate(0, 2, 0) // month + 1 from "current" first
	firstNext := firstOfMonth(next)
	limit := firstNext.AddDate(0, 1, 0) // first day after the next

	dsn := mustEnv("MYSQL_DSN")
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	part := "p" + firstNext.Format("2006_01")
	cutoff := limit.Format("2006-01-02")
	stmt := fmt.Sprintf(`
		ALTER TABLE transactions
		ADD PARTITION (PARTITION %s VALUES LESS THAN (TO_DAYS('%s')))
	`, part, cutoff)

	// Try create, ignore if exists
	log.Println(stmt)
	if _, err := db.ExecContext(ctx, stmt); err != nil {
		// swallow errors where partition already exists
		log.Printf("ensureNextPartition warning: %v\n", err)
	}
	return nil
}

func firstOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func newS3(ctx context.Context) (*s3.Client, error) {
	endpoint := os.Getenv("S3_ENDPOINT")
	region := mustEnv("S3_REGION")

	var cfg aws.Config
	var err error
	if endpoint != "" {
		resolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
			return aws.Endpoint{
				URL:               endpoint,
				PartitionID:       "aws",
				SigningRegion:     region,
				HostnameImmutable: true,
			}, nil
		})
		cfg, err = config.LoadDefaultConfig(ctx,
			awstypes.WithRegion(region),
			config.WithEndpointResolverWithOptions(resolver),
		)
	} else {
		cfg, err = config.LoadDefaultConfig(ctx, awstypes.WithRegion(region))
	}
	if err != nil {
		return nil, err
	}
	return s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true // MinIO
	}), nil
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("missing env %s", key)
	}
	return v
}
