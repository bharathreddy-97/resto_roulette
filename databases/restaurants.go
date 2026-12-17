package database

import (
	"context"
	"fmt"

	types "github.com/bharathreddy-97/resto_roulette/Types"
)

var configForRestaurants = dBConfig{
	userName: "root",
	password: "yourpassword",
	dBHost:   "mysql",
	dBPort:   "3306",
	dBName:   "myapp",
}

func FetchRestaurants(ctx context.Context) ([]*types.Restaurants, error) {
	db, err := configForRestaurants.connectToDb()
	if err != nil {
		fmt.Println("error connecting to db", err.Error())
		return nil, err
	}

	defer db.Close()
	rows, err := db.Query("SELECT name,food_type FROM Restaurants")
	if err != nil {
		fmt.Println("error fetching rows ", err.Error())
		return nil, err
	}
	if rows.Err() != nil {
		fmt.Println(rows.Err())
		return nil, err
	}

	var restaurants = make([]*types.Restaurants, 0)
	for rows.Next() {
		restaurant := types.Restaurants{}
		if err := rows.Scan(&restaurant.Name, &restaurant.FoodType); err != nil {
			fmt.Println("error while scanning rows ", err.Error())
			return nil, err
		}
		restaurants = append(restaurants, &restaurant)
	}

	return restaurants, nil
}

func AddRestaurants(ctx context.Context, restos []*types.Restaurants) error {
	db, err := configForRestaurants.connectToDb()
	if err != nil {
		fmt.Println("error connecting to db", err.Error())
		return err
	}
	defer db.Close()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	fmt.Println("Resto count for adding ", len(restos))
	for _, resto := range restos {
		fmt.Println("adding restos ", resto.Name, resto.FoodType)
		_, err := tx.ExecContext(ctx, "INSERT INTO Restaurants(name,food_type) VALUES (?, ?)", resto.Name, resto.FoodType)
		if err != nil {
			fmt.Println("error inserting into restaurants ", err.Error())
			continue
		}
	}
	err = tx.Commit()
	if err != nil {
		fmt.Println("error committing transaction ", err.Error())
		return err
	}

	return nil
}
