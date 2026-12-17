    CREATE DATABASE IF NOT EXISTS  myapp;

    USE myapp;

    CREATE TABLE IF NOT EXISTS  Restaurants(
        Id INT AUTO_INCREMENT PRIMARY KEY,
        name VARCHAR(250),
        food_type VARCHAR(250)
    );

    INSERT INTO Restaurants(name, food_type) VALUES ("Pizza Hut", "Pizza");
    INSERT INTO Restaurants(name, food_type) VALUES ("Mehfil", "Biryani");
    INSERT INTO Restaurants(name, food_type) VALUES ("Dominos", "Pizza");
    INSERT INTO Restaurants(name, food_type) VALUES ("Paradise", "Biryani");
    INSERT INTO Restaurants(name, food_type) VALUES ("Sha sha shandar shrawma", "Shwarma");
    INSERT INTO Restaurants(name, food_type) VALUES ("Pista House", "Biryani");
    INSERT INTO Restaurants(name, food_type) VALUES ("Antera", "Continental");
    INSERT INTO Restaurants(name, food_type) VALUES ("Brown Bear", "Bakery");