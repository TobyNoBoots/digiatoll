import type { Inventory, InventorySlot, Item } from "./data.model";
import { sendJsonData } from "./toolkit";


// get the users inventory
export async function getInventory() {
    let jsonBody = { "uuid": "586d2246-c300-4132-8890-6b389cdecf5a" }
    let result: any = await sendJsonData('/api/user/getinventory', "POST", jsonBody);
    let inventory: Inventory = result;
    let inventorySlots: InventorySlot[] = inventory.InventorySlots;

    // construct the inventory container
    const inventoryContainer = document.getElementById("#s-inventory-container") as HTMLElement;

    inventoryContainer.innerHTML = "";


    if (inventorySlots != null) {
        for (const slot of inventorySlots) {
            let result: any = await getItem(slot.ItemId);
            let item: Item = result;
            const pTag: HTMLParagraphElement = document.createElement('p');

            pTag.innerHTML = item.Name;

            if (inventoryContainer) {
                inventoryContainer.appendChild(pTag);
            } else {
                console.error(`Error! >> Couldn't find an element with the ID '#s-inventory-container'`)
            }
        };
    }
}

export async function getItem(itemId: number) {
    let jsonBody = { "ItemId": itemId }
    let result: any = await sendJsonData('/api/getItem', "POST", jsonBody);
    return result;
}