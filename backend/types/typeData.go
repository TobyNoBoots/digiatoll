package types

// type constructors
// uppercase field names means they are exported
type Item struct {
	Id          int
	Name        string
	ItemType    int
	Description string
	Sprite      string
	Sellprice   float32
	AreaId      int
}

type Equipment struct {
	Id            int
	Name          string
	EquipmentType int
	Description   string
	Sprite        string
	Durability    *int // can be null
	BuyPrice      int
	Stat          int
}

type Area struct {
	Id          int
	Name        string
	Description string
	Sprite      string
	ReqLvl      int
}

type User struct {
	Uuid         string
	Username     string
	PasswordHash string
}

type UserProfile struct {
	Uuid     string
	UserId   string
	Nickname string
	Bio      string
}

type Inventory struct {
	Uuid            string
	UserId          string
	Clams           int
	EquippedRodUuid string
	EquippedRodStat int
	InventoryItems  []InventoryItem
	EquipmentItems  []EquipmentInventoryItem
}

type EquipmentInventoryItem struct {
	Uuid          string
	InventoryUuid string
	Equipment     Equipment
	Uses          int
}

type InventoryItem struct {
	Id          int
	InventoryId string
	ItemId      int
	SlotNumber  int
	Item        Item
}
