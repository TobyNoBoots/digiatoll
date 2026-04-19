// types go here

export interface Item {
    Id: number
    Name: string
    ItemType: number
    Description: string
    Sprite: string
    Sellprice: number
    AreaId: number
}

export interface Equipment {
    Id: number
    Name: string
    EquipmentType: number
    Description: string
    Sprite: string
    BuyPrice: number
    Durability: number
    Stat: number
}

export interface Area {
    Id: number
    Name: string
    Description: string
    Sprite: string
    ReqLvl: number
}

export interface Inventory {
    Clams: number
    EquippedRodUuid: string
    EquippedRodStat: number
    InventoryItems: InventoryItem[]
    EquipmentItems: EquipmentInventoryItem[]
}

export interface InventoryItem {
    Id: number
    SlotNumber: number
    Item: Item
}

export interface EquipmentInventoryItem {
    Uuid: string
    InventoryUuid: string
    Equipment: Equipment
    Uses: number
}