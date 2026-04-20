package database

// This is where I'll keep my database related functions

import (
	// Provides SQL database functionality

	"database/sql"
	"digiatoll/backend/types"
	"errors"
	"fmt" // For printing messages

	// For logging errors
	"os"
	"time"

	// For loading .env files

	"github.com/joho/godotenv"
	"github.com/lib/pq"
	_ "github.com/lib/pq" // Import pq for PostgreSQL driver
)

// declare the database variable. we will reuse this
var db *sql.DB

// load our .env
// must be called by the main function
func LoadEnv() error {
	if err := godotenv.Load(); err != nil {
		return fmt.Errorf("No .env file found (expected in Docker), using environment variables.")
	}

	return nil
}

// build the connection string
func buildConnStr() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_DATABASE"),
	)
}

// return a database pool after connecting
// must be called by the main function
func Database() error {
	var err error
	db, err = sql.Open("postgres", buildConnStr())

	if err != nil {
		return fmt.Errorf("error: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(time.Hour)

	return db.Ping()
}

// this function will return all the rows in the item table that corrospond to the area id
func GetItems(areaId int, itemType int) ([]types.Item, error) {
	//initalize the items array
	var items []types.Item
	// query the database
	rows, err := db.Query("SELECT id, name, type, description, sprite, sell_price, area_id FROM data.items WHERE area_id = $1 AND type = $2", areaId, itemType)

	if err != nil {
		return nil, fmt.Errorf("error: %w", err)
	}

	defer rows.Close() // Ensure connection closes after function ends

	// push each row to the items array
	for rows.Next() {
		var item types.Item
		// Scan each column into the struct fields
		if err := rows.Scan(&item.Id, &item.Name, &item.ItemType, &item.Description, &item.Sprite, &item.Sellprice, &item.AreaId); err != nil {
			return nil, fmt.Errorf("row scan: %w", err)
		}
		items = append(items, item)
	}
	return items, err
}

// get an item by id
func GetItembyId(itemId int) (types.Item, error) {
	//initalize the items array
	var item types.Item
	// query the database
	err := db.QueryRow("SELECT id, name, type, description, sprite, sell_price, area_id FROM data.items WHERE id = $1", itemId).Scan(&item.Id, &item.Name, &item.ItemType, &item.Description, &item.Sprite, &item.Sellprice, &item.AreaId)

	if err != nil {
		return types.Item{}, fmt.Errorf("row scan: %w", err)
	}

	return item, err
}

// return all the areas
func GetAreas() ([]types.Area, error) {
	//initalize the area array
	var areas []types.Area
	// query the database
	rows, err := db.Query("SELECT id, name, description, sprite, req_lvl FROM data.areas")

	if err != nil {
		return nil, fmt.Errorf("failed to query areas: %w", err)
	}

	defer rows.Close() // Ensure connection closes after function ends

	// push each row to the items array
	for rows.Next() {
		var area types.Area
		// Scan each column into the struct fields
		if err := rows.Scan(&area.Id, &area.Name, &area.Description, &area.Sprite, &area.ReqLvl); err != nil {
			return nil, fmt.Errorf("row scan: %w", err)
		}
		areas = append(areas, area)
	}
	return areas, err
}

// -----------------------------------------------------------
// --------------------------- user account creation
// -----------------------------------------------------------

// create a user
// this handles inserting a user as well as creating their profile and inventory
// I'm using sql transactions to make sure everything happens at the same time and to make sure it undoes any database insertions if the others fail
func CreateUser(username string, hashpass64 string, salt64 string) (string, error) {
	// ---------------------------- starting the "transaction"
	transaction, err := db.Begin()

	if err != nil {
		return "", fmt.Errorf("starting the transaction: %w", err)
	}

	// we can defer to the start of this transcation here if anything further down fails
	defer func() {
		_ = transaction.Rollback()
	}()

	uuid, err := insertUser(transaction, username, hashpass64, salt64)
	if err != nil {
		// this will trigger our rollback from earlier if it fails
		return "", err
	}

	if err = insertProfile(transaction, uuid, username); err != nil {
		return "", err
	}

	if err = insertInventory(transaction, uuid); err != nil {
		return "", err
	}

	// if we make it this far, we can assume that we didn't get any errors. we can go ahead with committing transaction
	if err = transaction.Commit(); err != nil {
		return "", fmt.Errorf("committing transaction: %w", err)
	}

	return uuid, nil

}

// insert the user into the database
func insertUser(transaction *sql.Tx, username string, hashPass64 string, salt64 string) (string, error) {
	// create the insert sql
	insertSQL := `INSERT INTO data.users (username, password_hash, password_salt) VALUES (LOWER($1), $2, $3) RETURNING uuid`

	var uuid string

	// insert the new data and return the user id of the newly created entry
	err := transaction.QueryRow(insertSQL, username, hashPass64, salt64).Scan(&uuid)

	if err != nil {
		// if the error was for a duplicate user, alert the user
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return "", fmt.Errorf("username already exists: %v", username)
		}
		return "", fmt.Errorf("Failed to create user: %v", err)
	}

	return uuid, nil
}

func insertProfile(transaction *sql.Tx, uuid string, username string) error {
	insertSQL := `INSERT INTO data.user_profiles (user_uuid, nickname, bio) VALUES ($1, $2, $3)`

	_, err := transaction.Exec(insertSQL, uuid, username, "")

	// return an error if we get one
	if err != nil {
		return fmt.Errorf("Failed to create user: %v", err)
	}
	// if we return nothing, we can assume that the transaction was successful
	return nil

}

func insertInventory(transaction *sql.Tx, uuid string) error {
	insertSQL := `INSERT INTO data.inventories (user_uuid) VALUES ($1)`

	_, err := transaction.Exec(insertSQL, uuid)

	// return an error if we get one
	if err != nil {
		return fmt.Errorf("Failed to create user: %v", err)
	}
	// if we return nothing, we can assume that the transaction was successful
	return nil

}

// -----------------------------------------------------------
// ------------------------------- user authentication
// -----------------------------------------------------------

// grab a user's hash and salt for authentication
// also grab the users nickname from the profile table
func FetchUserLogin(username string) (string, string, string, string, error) {
	// set up the variables to hold the hash and salt
	var salt string
	var hash string
	var userId string
	var nickname string

	// query the database and return the hash and salt if the user exits
	rows, err := db.Query(`
	SELECT u.password_hash, u.password_salt, u.uuid, p.nickname 
	FROM data.users u 
	JOIN data.user_profiles p
	ON u.uuid = p.user_uuid
	WHERE username = LOWER($1)`, username)

	if err != nil {
		return "null", "null", "null", "null", fmt.Errorf("getting user info: %w", err)
	}

	defer rows.Close() // Ensure connection closes after function ends

	for rows.Next() {
		// copy the information from the rows to our variables
		if err = rows.Scan(&hash, &salt, &userId, &nickname); err != nil {
			return "null", "null", "null", "null", fmt.Errorf("row scan: %w", err)
		}
	}

	// return the hash and salt
	return hash, salt, userId, nickname, err

}

// -----------------------------------------------------------
// ------------------------------- User Inventory
// -----------------------------------------------------------

func FetchInventory(uuid string) (types.Inventory, error) {
	// ---------------------------- starting the "transaction"
	transaction, err := db.Begin()

	if err != nil {
		return types.Inventory{}, fmt.Errorf("starting the transaction: %w", err)
	}

	// we can defer to the start of this transaction here if anything further down fails
	defer func() {
		_ = transaction.Rollback()
	}()

	inventory, err := retrieveUserInventoryTable(transaction, uuid)
	if err != nil {
		// this will trigger our rollback from earlier if it fails
		return types.Inventory{}, err
	}

	inventoryItems, err := retrieveUserInventoryItems(transaction, inventory.Uuid)
	if err != nil {
		// this will trigger our rollback from earlier if it fails
		return types.Inventory{}, err
	}
	inventory.InventoryItems = inventoryItems

	equipmentItems, err := retrieveUserEquipmentItems(transaction, inventory.Uuid)
	if err != nil {
		// this will trigger our rollback from earlier if it fails
		return types.Inventory{}, err
	}
	inventory.EquipmentItems = equipmentItems

	equippedRodUuid, equippedRodStat, err := retrieveUserCurrentEquippedRod(transaction, inventory.Uuid)
	if err != nil {
		// this will trigger our rollback from earlier if it fails
		return types.Inventory{}, err
	}
	inventory.EquippedRodUuid = equippedRodUuid
	inventory.EquippedRodStat = equippedRodStat

	if err := transaction.Commit(); err != nil {
		return types.Inventory{}, fmt.Errorf("committing transaction: %w", err)
	}

	return inventory, nil
}

func retrieveUserInventoryTable(transaction *sql.Tx, uuid string) (types.Inventory, error) {
	//initalize the item inventory
	var inventory types.Inventory

	selectSQL := `SELECT uuid, user_uuid, clams FROM data.inventories WHERE user_uuid = $1`
	// query the database
	err := transaction.QueryRow(selectSQL, uuid).Scan(&inventory.Uuid, &inventory.UserId, &inventory.Clams)

	if err != nil {
		return inventory, fmt.Errorf("error: %w", err)
	}

	return inventory, nil
}

func retrieveUserInventoryItems(transaction *sql.Tx, inventoryId string) ([]types.InventoryItem, error) {
	//initalize the inventory
	var inventoryItems []types.InventoryItem
	selectSQL := `SELECT s.id, s.inventory_uuid, s.itemid, s.slot, i.id, i.name, i.type, i.description, i.sprite, i.sell_price, i.area_id  FROM data.item_inventory s JOIN data.items i ON s.itemid = i.id WHERE inventory_uuid = $1 ORDER BY s.slot ASC`
	// query the database
	rows, err := transaction.Query(selectSQL, inventoryId)

	if err != nil {
		return nil, fmt.Errorf("error: %w", err)
	}

	defer rows.Close() // Ensure connection closes after function ends

	// push each row to the inventoryitem array
	for rows.Next() {
		var inventoryItem types.InventoryItem
		var item types.Item

		// Scan each column into the struct fields
		if err := rows.Scan(&inventoryItem.Id, &inventoryItem.InventoryId, &inventoryItem.ItemId, &inventoryItem.SlotNumber, &item.Id, &item.Name, &item.ItemType, &item.Description, &item.Sprite, &item.Sellprice, &item.AreaId); err != nil {
			return nil, fmt.Errorf("row scan: %w", err)
		}
		inventoryItem.Item = item
		inventoryItems = append(inventoryItems, inventoryItem)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading rows: %w", err)
	}
	return inventoryItems, nil
}

func retrieveUserEquipmentItems(tx *sql.Tx, inventory_uuid string) ([]types.EquipmentInventoryItem, error) {
	var equipmentItems []types.EquipmentInventoryItem

	// grab all equipment belonging to the user
	equipmentQuery := `SELECT i.uuid, i.inventory_uuid, i.uses, e.id, e.name, e.type, e.description, e.sprite, e.durability, e.stat FROM data.equipment_inventory i JOIN data.equipment e ON i.equipment_id = e.id WHERE inventory_uuid = $1 ORDER BY e.type ASC`

	rows, err := tx.Query(equipmentQuery, inventory_uuid)

	if err != nil {
		return nil, fmt.Errorf("failed to get equipment inventory: %w", err)
	}

	for rows.Next() {
		var equipmentInventoryItem types.EquipmentInventoryItem
		var equipmentItem types.Equipment

		err = rows.Scan(&equipmentInventoryItem.Uuid, &equipmentInventoryItem.InventoryUuid, &equipmentInventoryItem.Uses, &equipmentItem.Id, &equipmentItem.Name, &equipmentItem.EquipmentType, &equipmentItem.Description, &equipmentItem.Sprite, &equipmentItem.Durability, &equipmentItem.Stat)

		if err != nil {
			return nil, fmt.Errorf("equipment row scan error: %w", err)
		}
		equipmentInventoryItem.Equipment = equipmentItem
		equipmentItems = append(equipmentItems, equipmentInventoryItem)

	}

	return equipmentItems, nil

}

func retrieveUserCurrentEquippedRod(tx *sql.Tx, inventory_uuid string) (string, int, error) {
	var equippedRodUuid string
	var equippedRodStat int

	// grab the currently equipped rod
	equippedQuery := `
		SELECT equipment_inventory_uuid, stat
		FROM data.equipped_items
		WHERE inventory_uuid = $1 AND equipment_type = 1
	`

	err := tx.QueryRow(equippedQuery, inventory_uuid).Scan(&equippedRodUuid, &equippedRodStat)

	if err == sql.ErrNoRows {
		return "No Item Equipped", 0, nil
	}

	if err != nil {
		return "", 0, fmt.Errorf("failed to get equipment inventory: %w", err)
	}

	return equippedRodUuid, equippedRodStat, nil

}

func getInventoryUuid(tx *sql.Tx, userUuid string) (string, error) {
	var inventoryUuid string

	// grab the users inventoryuuid
	uuidQuery := `
		SELECT uuid
		FROM data.inventories
		WHERE user_uuid = $1
	`
	err := tx.QueryRow(uuidQuery, userUuid).Scan(&inventoryUuid)

	if err != nil {
		return "", fmt.Errorf("failed to get user's inventory uuid: %w", err)
	}

	return inventoryUuid, nil
}

func SellItem(uuid string, slotId int) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("could not start transaction: %w", err)
	}
	defer tx.Rollback() // safe rollback if commit not reached

	// fetch slot with ownership check
	var slot types.InventoryItem
	var sellPrice int
	querySlot := `
        SELECT s.id, s.inventory_uuid, s.itemid, s.slot, it.sell_price
        FROM data.item_inventory s
        JOIN data.inventories i ON s.inventory_uuid = i.uuid
        JOIN data.items it ON s.itemid = it.id
        WHERE s.id = $1 AND i.user_uuid = $2
        FOR UPDATE
    `
	err = tx.QueryRow(querySlot, slotId, uuid).Scan(
		&slot.Id, &slot.InventoryId, &slot.ItemId, &slot.SlotNumber, &sellPrice,
	)
	if err != nil {
		return fmt.Errorf("slot not found or not yours: %w", err)
	}

	// remove the item from the slot
	_, err = tx.Exec(`DELETE FROM data.item_inventory WHERE id = $1`, slotId)
	if err != nil {
		return fmt.Errorf("failed to remove item: %w", err)
	}

	// add sell price to user's clams
	_, err = tx.Exec(`UPDATE data.inventories SET clams = clams + $1 WHERE user_uuid = $2`, sellPrice, uuid)
	if err != nil {
		return fmt.Errorf("failed to add clams: %w", err)
	}

	// commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func AddItemToInventory(uuid string, itemId string) error {
	// ---------------------------- starting the "transaction"
	transaction, err := db.Begin()

	if err != nil {
		return fmt.Errorf("starting the transaction: %w", err)
	}

	// retrieve the inventory to grab the inventoryid
	inventory, err := retrieveUserInventoryTable(transaction, uuid)
	if err != nil {
		return fmt.Errorf("retrieving inventory: %w", err)
	}

	inventoryId := inventory.Uuid

	// check for inventory limit
	var itemCount int64
	const countSQL = `
        SELECT COUNT(*) FROM data.item_inventory
        WHERE inventory_uuid = $1;
    `
	err = transaction.QueryRow(countSQL, inventoryId).Scan(&itemCount)
	if err != nil {
		return fmt.Errorf("querying item count: %w", err)
	}

	if itemCount >= 25 {
		return fmt.Errorf("inventory is full (max 25 items)")
	}

	var maxSlot sql.NullInt64
	const maxSlotSQL = `
		SELECT MAX(slot) FROM data.item_inventory
		WHERE inventory_uuid = $1;
	`
	err = transaction.QueryRow(maxSlotSQL, inventoryId).Scan(&maxSlot)
	if err != nil {
		return fmt.Errorf("querying max slot: %w", err)
	}

	nextSlot := int64(1) // default when there are no rows yet

	if maxSlot.Valid {
		nextSlot = maxSlot.Int64 + 1
	}

	const insertSQL = `
		INSERT INTO data.item_inventory (inventory_uuid, slot, itemid)
		VALUES ($1, $2, $3);
	`
	_, err = transaction.Exec(insertSQL, inventoryId, nextSlot, itemId)
	if err != nil {
		return fmt.Errorf("inserting into new slot: %w", err)
	}

	// commit the transaction
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil

}

// -----------------------------------------------------------
// ------------------------------- Equipment
// -----------------------------------------------------------

// this function will return all the rows in the equipment table
func GetEquipment() ([]types.Equipment, error) {
	//initalize the equipments array
	var equipments []types.Equipment
	// query the database
	rows, err := db.Query(
		`SELECT id, name, type, description, sprite, buy_price, durability, stat
		FROM data.equipment
		ORDER BY stat ASC
		`)

	if err != nil {
		return nil, fmt.Errorf("error: %w", err)
	}

	defer rows.Close() // Ensure connection closes after function ends

	// push each row to the equipments array
	for rows.Next() {
		var equipment types.Equipment
		// Scan each column into the struct fields
		if err := rows.Scan(&equipment.Id, &equipment.Name, &equipment.EquipmentType, &equipment.Description, &equipment.Sprite, &equipment.BuyPrice, &equipment.Durability, &equipment.Stat); err != nil {
			return nil, fmt.Errorf("row scan: %w", err)
		}
		equipments = append(equipments, equipment)
	}
	return equipments, err
}

// add equipment to users inventory
func BuyEquipment(userUuid string, equipmentId int) error {
	// start the transaction
	tx, err := db.Begin()

	if err != nil {
		return fmt.Errorf("starting the transaction: %w", err)
	}
	defer tx.Rollback() // safe rollback if commit not reached

	var currentClams int
	var inventoryUuid string
	var equipmentItem types.Equipment

	// select the clam amount from the users row on the inventory table
	clamQuery := ` 
		SELECT clams, uuid
		FROM data.inventories
		WHERE user_uuid = $1
		FOR UPDATE;
	`
	err = tx.QueryRow(clamQuery, userUuid).Scan(&currentClams, &inventoryUuid)

	if err != nil {
		return fmt.Errorf("failed to get users clams: %w", err)
	}

	// get the equipment item in question
	equipmentQuery := `
		SELECT id, name, description, sprite, type, durability, buy_price, stat
		FROM data.equipment
		WHERE id = $1
	`
	err = tx.QueryRow(equipmentQuery, equipmentId).Scan(&equipmentItem.Id, &equipmentItem.Name, &equipmentItem.Description, &equipmentItem.Sprite, &equipmentItem.EquipmentType, &equipmentItem.Durability, &equipmentItem.BuyPrice, &equipmentItem.Stat)

	if err != nil {
		return fmt.Errorf("failed to get item: %w", err)
	}

	if currentClams < equipmentItem.BuyPrice {
		return fmt.Errorf("Not enough clams: %w", err)
	}

	// subtract the items price from user's clams
	_, err = tx.Exec(`UPDATE data.inventories SET clams = clams - $1 WHERE user_uuid = $2`, equipmentItem.BuyPrice, userUuid)
	if err != nil {
		return fmt.Errorf("failed to subtract clams: %w", err)
	}

	// finally, insert the purchased equipment item into the users equipment inventory
	_, err = tx.Exec(`INSERT INTO data.equipment_inventory (inventory_uuid, equipment_id, uses) VALUES ($1, $2, $3)`, inventoryUuid, equipmentItem.Id, equipmentItem.Durability)
	if err != nil {
		return fmt.Errorf("failed to add item to users equipment inventory: %w", err)
	}

	// commit the transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil

}

// equip an equipment item
func EquipEquipmentItem(uuid string, equipmentItemUuid string) error {
	// inventory uuid
	var inventoryUuid string

	// equipment inventory uuid
	var equipmentInventoryUuid string

	// values for the equipment item
	var equipmentItemId string
	var equipmentItemStat string
	var equipmentItemType string

	// start the transaction
	tx, err := db.Begin()

	if err != nil {
		return fmt.Errorf("starting the transaction: %w", err)
	}
	defer tx.Rollback()

	// grab the users inventoryuuid
	uuidQuery := `
		SELECT uuid
		FROM data.inventories
		WHERE user_uuid = $1
	`
	err = tx.QueryRow(uuidQuery, uuid).Scan(&inventoryUuid)

	if err != nil {
		return fmt.Errorf("failed to get user's inventory uuid: %w", err)
	}

	// check to make sure the user actually owns the equipment item and grab its stats
	equipmentCheckQuery := `
		SELECT einv.uuid, einv.equipment_id, e.stat, e.type
		FROM data.equipment_inventory einv
		JOIN data.equipment e
		ON einv.equipment_id = e.id
		WHERE uuid = $1 AND inventory_uuid = $2
	`
	err = tx.QueryRow(equipmentCheckQuery, equipmentItemUuid, inventoryUuid).Scan(&equipmentInventoryUuid, &equipmentItemId, &equipmentItemStat, &equipmentItemType)

	if err != nil {
		return fmt.Errorf("equipment item not found, or not your item: %w", err)
	}

	// SQL syntax for inserting the equipment into the table
	// if it conflicts with the database check, update instead
	insertEquipmentItem := `
		INSERT INTO data.equipped_items (equipment_inventory_uuid, equipment_type, stat, inventory_uuid)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (inventory_uuid, equipment_type) DO UPDATE
		SET equipment_inventory_uuid = EXCLUDED.equipment_inventory_uuid,
		equipment_type = EXCLUDED.equipment_type,
		stat = EXCLUDED.stat;
	`

	// try to insert item into the table
	_, err = tx.Exec(insertEquipmentItem, equipmentInventoryUuid, equipmentItemType, equipmentItemStat, inventoryUuid)

	if err != nil {
		return fmt.Errorf("failed to insert equipment: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// unequip an equipment item
func UnequipEquipmentItem(uuid string) error {
	// inventory uuid
	var inventoryUuid string

	// start the transaction
	tx, err := db.Begin()

	if err != nil {
		return fmt.Errorf("starting the transaction: %w", err)
	}
	defer tx.Rollback()

	// grab the users inventoryuuid
	uuidQuery := `
		SELECT uuid
		FROM data.inventories
		WHERE user_uuid = $1
	`
	err = tx.QueryRow(uuidQuery, uuid).Scan(&inventoryUuid)

	if err != nil {
		return fmt.Errorf("failed to get user's inventory uuid: %w", err)
	}

	deleteQuery := `
		DELETE
		FROM data.equipped_items
		WHERE inventory_uuid = $1
	`

	_, err = tx.Exec(deleteQuery, inventoryUuid)

	if err == sql.ErrNoRows {
		return fmt.Errorf("Nothing to unequip: %w", err)
	}

	if err != nil {
		return fmt.Errorf("failed to unequip equipment: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil

}

// update the durability of the players equipment
func UpdateDurability(equipmentUuid string) error {
	var remainingUses int

	tx, err := db.Begin()

	if err != nil {
		return fmt.Errorf("starting the transaction: %w", err)
	}
	defer tx.Rollback()

	// update query
	// return the remaining uses
	updateSQL := `
	UPDATE data.equipment_inventory
	SET	uses = uses - 1
	WHERE uuid = $1
	RETURNING uses
	`

	err = tx.QueryRow(updateSQL, equipmentUuid).Scan(&remainingUses)

	if err == sql.ErrNoRows {
		return fmt.Errorf("equipment item does not exist: %w", err)
	}

	if err != nil {
		return fmt.Errorf("failed to update durability: %w", err)
	}

	// delete query
	deleteSQL := `
	DELETE FROM data.equipment_inventory
	WHERE uuid = $1
	`

	// if remaining uses is less than one, delete the equipment from the players equipment inventory
	if remainingUses < 1 {
		_, err = tx.Exec(deleteSQL, equipmentUuid)

		if err != nil {
			return fmt.Errorf("failed to update durability: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil
}

// --------------------- exp and levels

// get the users level and exp
func GetUserLvl(userUuid string) (int, int, error) {
	var currentLevel int
	var currentExp int

	lvlQuery := `
		SELECT lvl, exp
		FROM data.user_profiles
		WHERE user_uuid = $1
	`
	err := db.QueryRow(lvlQuery, userUuid).Scan(&currentLevel, &currentExp)

	if err != nil {
		return 0, 0, fmt.Errorf("failed get users exp and level: %w", err)
	}

	return currentLevel, currentExp, nil
}

// add exp to the users exp
// also raise their level if its above the required exp threshold
func AddExp(userUuid string, expToAdd int, requiredExp int) error {
	var currentExp int
	// start the transaction
	tx, err := db.Begin()

	if err != nil {
		return fmt.Errorf("starting the transaction: %w", err)
	}
	defer tx.Rollback()

	// add the exp to the users column table
	addExpSQL := `
		UPDATE data.user_profiles
		SET exp = exp + $1
		WHERE user_uuid = $2
		RETURNING exp
	`

	err = tx.QueryRow(addExpSQL, expToAdd, userUuid).Scan(&currentExp)
	if err != nil {
		return fmt.Errorf("error adding exp: %w", err)
	}

	if currentExp >= requiredExp {
		levelUpSQL := `
		UPDATE data.user_profiles
		SET lvl = lvl + 1, exp = exp - $1
		WHERE user_uuid = $2
	`

		_, err = tx.Exec(levelUpSQL, requiredExp, userUuid)
		if err != nil {
			return fmt.Errorf("error leveling up: %w", err)
		}
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil

}
