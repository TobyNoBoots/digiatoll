import type { Inventory, InventorySlot } from "./data.model";
import { getJsonData } from "./toolkit";

// get the users inventory
export async function getInventory() {
    let result: any = await getJsonData('/api/user/getinventory');
    let inventory: Inventory = result;
    let inventorySlots: InventorySlot[] = inventory.InventorySlots;

    // construct the inventory container
    const inventoryContainer = document.getElementById("s-inventory-container") as HTMLElement;

    // construct the currency element
    const currencyContainer = document.getElementById('s-currency') as HTMLParagraphElement;

    // reset the divs
    inventoryContainer.innerHTML = "";
    currencyContainer.innerHTML = "";

    currencyContainer.innerHTML = `Clams: ${inventory.Currency.toString()}`;

    if (inventorySlots != null) {
        for (const slot of inventorySlots) {
            const itemImage: HTMLImageElement = document.createElement('img');

            itemImage.src = `/images/${slot.Item.Sprite}`;

            if (inventoryContainer) {
                inventoryContainer.appendChild(itemImage);
            } else {
                console.error(`Error! >> Couldn't find an element with the ID '#s-inventory-container'`)
            }
        };
    }

}