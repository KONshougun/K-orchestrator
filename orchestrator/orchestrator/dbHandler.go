package orchestrator

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func (o *Orchestrator) initDbConn() (*pgxpool.Pool, error) {
	ctx := context.Background()

	dbKey := []string{
		"USERNAME", "PASSWORD", "IP", "NAME",
	}
	var dbData []string = make([]string, 4)

	for i := range dbKey {
		value, found := getEnvData("DB_" + dbKey[i])
		if !found {
			return nil, fmt.Errorf("%s NOT FOUND", dbKey[i])
		}
		
		dbData[i] = value
	}

	pool, err := pgxpool.New(
		ctx,
		fmt.Sprintf("postgres://%s:%s@%s:5432/%s",
			dbData[0], dbData[1], dbData[2], dbData[3]),
	)
	if err != nil {
		return nil, err
	}

	if err = pool.Ping(ctx); err != nil {
		return nil, err
	}

	return pool, nil
}
func (o *Orchestrator) addError(entity string, msg string){
	o.pool.Exec(context.Background(), "")
}