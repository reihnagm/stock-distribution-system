package integration_test

import (
	"context"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"stock-distribution/backend/internal/database"
	"stock-distribution/backend/internal/inventory"
)

func integrationDB(t *testing.T) *gorm.DB {
	t.Helper()
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1")
	}
	dsn := getenv("TEST_DATABASE_URL", "host=localhost user=postgres password=postgres dbname=stock_distribution port=5432 sslmode=disable")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestPostgresAndRedisReachable(t *testing.T) {
	db := integrationDB(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Ping(); err != nil {
		t.Fatal(err)
	}
	rdb := redis.NewClient(&redis.Options{Addr: getenv("TEST_REDIS_ADDR", "localhost:6379")})
	defer rdb.Close()
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentStockCannotGoNegative(t *testing.T) {
	db := integrationDB(t)
	if err := db.AutoMigrate(&database.InventoryStock{}, &database.InventoryMovement{}); err != nil {
		t.Fatal(err)
	}
	// Dedicated high IDs keep this test isolated from seed data.
	const locationID, productID, batchID uint = 990001, 990002, 990003
	db.Where("location_type=? AND location_id=? AND product_id=? AND batch_id=?", "STORE", locationID, productID, batchID).Delete(&database.InventoryStock{})
	db.Where("reference_type=?", "integration_race").Delete(&database.InventoryMovement{})
	if err := db.Create(&database.InventoryStock{LocationType: "STORE", LocationID: locationID, ProductID: productID, BatchID: batchID, Quantity: 10}).Error; err != nil {
		t.Fatal(err)
	}

	inv := inventory.NewService(db)
	var success int64
	var wg sync.WaitGroup
	for i := 0; i < 25; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			err := db.Transaction(func(tx *gorm.DB) error {
				return inv.ChangeStock(tx, "STORE", locationID, productID, batchID, -1, "TEST_OUT", "integration_race", uint(n+1), 1)
			})
			if err == nil {
				atomic.AddInt64(&success, 1)
			}
		}(i)
	}
	wg.Wait()
	if success != 10 {
		t.Fatalf("expected exactly 10 successful deductions, got %d", success)
	}
	var stock database.InventoryStock
	if err := db.Where("location_type=? AND location_id=? AND product_id=? AND batch_id=?", "STORE", locationID, productID, batchID).First(&stock).Error; err != nil {
		t.Fatal(err)
	}
	if stock.Quantity != 0 {
		t.Fatalf("stock must be 0, got %d", stock.Quantity)
	}
}

func getenv(k, v string) string {
	if x := os.Getenv(k); x != "" {
		return x
	}
	return v
}
