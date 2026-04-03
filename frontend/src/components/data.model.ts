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
}

export interface Area {
    Id: number
    Name: string
    Description: string
    Sprite: string
}

export interface Inventory {
    Currency: number
    InventorySlots: InventorySlot[]
}

export interface InventorySlot {
    Id: number
    SlotNumber: number
    Item: Item
}