import type { Inventory, InventorySlot } from "./data.model";
import { getJsonData, sendJsonData } from "./toolkit";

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
            // construct the item elements
            const itemAnchor: HTMLAnchorElement = document.createElement('a');
            const itemImage: HTMLImageElement = document.createElement('img');

            itemImage.id = slot.Id.toString();
            itemImage.src = `/images/${slot.Item.Sprite}`;

            // append the image to the anchor element
            itemAnchor.append(itemImage);

            // add the event listener to sell the item when it's clicked
            itemAnchor.addEventListener("click", (e: any) => sell(e));

            if (inventoryContainer) {
                inventoryContainer.appendChild(itemAnchor);
            } else {
                console.error(`Error! >> Couldn't find an element with the ID '#s-inventory-container'`)
            }
        };
    }
}

// sell the selected item
export async function sell(e: any) {
    // grab the slots id from the item
    let slotId = parseInt(e.target.id);
    let json = { 'slotId': slotId }

    // send the item to be sold to the api
    let result: any = await sendJsonData('/api/user/sellitem', 'POST', json);

    getInventory();
}