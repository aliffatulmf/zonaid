package bootstrap

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/aliffatulmf/zonaid/internal/repository/pg"
	"github.com/aliffatulmf/zonaid/internal/rest"
	"github.com/aliffatulmf/zonaid/internal/usecase"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func Start() error {
	if err := godotenv.Load(); err != nil {
		log.Println(".env not found, using env vars")
	}

	pool, err := newPgPool()
	if err != nil {
		return fmt.Errorf("DB fail: %w", err)
	}
	defer pool.Close()

	mux := setupMux(pool)

	log.Println("Server is running on port 8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		return fmt.Errorf("server fail: %w", err)
	}
	return nil
}

func newPgPool() (*pgxpool.Pool, error) {
	dsnStr, err := buildDSN()
	if err != nil {
		return nil, err
	}
	return pgxpool.New(context.Background(), dsnStr)
}

func buildDSN() (string, error) {
	keys := map[string]string{
		"DB_HOST": "host",
		"DB_PORT": "port",
		"DB_USER": "user",
		"DB_PASS": "password",
		"DB_NAME": "dbname",
	}

	dsn := ""
	for envKey, dsnKey := range keys {
		value, found := os.LookupEnv(envKey)
		if !found {
			return "", fmt.Errorf("%s not set", envKey)
		}
		if dsn != "" {
			dsn += " "
		}
		dsn += fmt.Sprintf("%s=%s", dsnKey, value)
	}
	return dsn, nil
}

func setupMux(pool *pgxpool.Pool) *http.ServeMux {
	mux := http.NewServeMux()

	provinsiRepo := pg.NewProvinsiRepository(pool)
	kotaRepo := pg.NewKotaRepository(pool)
	kecamatanRepo := pg.NewKecamatanRepository(pool)
	desaRepo := pg.NewDesaRepository(pool)

	provinsiUC := usecase.NewProvinceUseCase(provinsiRepo)
	kotaUC := usecase.NewKotaUseCase(kotaRepo)
	kecamatanUC := usecase.NewKecamatanUseCase(kecamatanRepo)
	desaUC := usecase.NewDesaUseCase(desaRepo)

	provinsiHandler := rest.NewProvinsiHandler(provinsiUC)
	kotaHandler := rest.NewKotaHandler(kotaUC)
	kecamatanHandler := rest.NewKecamatanHandler(kecamatanUC)
	desaHandler := rest.NewDesaHandler(desaUC)

	mux.HandleFunc("/provinsi", provinsiHandler.GetProvinsi)
	mux.HandleFunc("/kota/{code}", kotaHandler.GetKotaByProvinsiCode)
	mux.HandleFunc("/kecamatan/{code}", kecamatanHandler.GetKecamatanByKotaCode)
	mux.HandleFunc("/desa/{code}", desaHandler.GetDesaByKecamatanCode)

	return mux
}
