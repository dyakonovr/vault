package transaction

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"vault/internal/infrastructure/persistence/postgres/testhelper"
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	host, port, terminate, err := testhelper.StartContainer(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	defer terminate()

	dsn := fmt.Sprintf("host=%s user=test password=test dbname=test port=%s sslmode=disable", host, port)
	moduleRoot := filepath.Join("..", "..", "..", "..", "..")

	if err := testhelper.InitDB(dsn, moduleRoot); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}

	os.Exit(m.Run())
}
