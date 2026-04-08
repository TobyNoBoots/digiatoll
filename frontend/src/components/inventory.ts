// TODO refactor the item elements to be buttons so they can be disabled during the sell request, to avoid spam clicking
import type { Inventory, InventoryItem } from "./data.model";
import { getJsonData, sendJsonData } from "./toolkit";

// get the users inventory
export async function getInventory() {
    let result: any = await getJsonData('/api/user/getinventory');
    let inventoryData: Inventory = result;
    let InventoryItems: InventoryItem[] = inventoryData.InventoryItems;

    console.log(inventoryData);

    // constructan empty placeholder inventory
    const inventory = new Array(25).fill(null);

    // construct the inventory container
    const inventoryContainer = document.getElementById("s-inventory-container") as HTMLElement;

    // construct the currency element
    const currencyContainer = document.getElementById('s-currency') as HTMLParagraphElement;

    // reset the divs
    inventoryContainer.innerHTML = "";
    currencyContainer.innerHTML = "";

    currencyContainer.innerHTML = `Clams: ${inventoryData.Clams.toString()}`;

    if (InventoryItems != null) {
        for (const slot of InventoryItems) {
            // grab the first empty a item slot and delete it
            let emptyItem = inventory.indexOf(null);
            inventory.splice(emptyItem, 1);
            // construct the item elements
            const itemButton: HTMLButtonElement = document.createElement('button');
            const itemImage: HTMLImageElement = document.createElement('img');

            itemButton.id = `type-${slot.Item.ItemType}`;
            itemButton.dataset.slotId = slot.Id.toString();

            itemImage.src = `/images/${slot.Item.Sprite}`;

            // append the image to the anchor element
            itemButton.append(itemImage);

            // add the event listener to sell the item when it's clicked
            itemButton.addEventListener("click", (e: any) => sell(e));

            if (inventoryContainer) {
                inventory.push(itemButton);
            } else {
                console.error(`Error! >> Couldn't find an element with the ID '#s-inventory-container'`)
            }


        }

    }
    // reverse the inventory so the empty slots are at the end
    inventory.reverse();

    for (const item of inventory) {
        const emptyItemButton: HTMLButtonElement = document.createElement('button');
        emptyItemButton.id = `type-empty`;
        const emptyItemImage: HTMLImageElement = document.createElement('img');
        emptyItemButton.append(emptyItemImage);

        if (item != null) {
            inventoryContainer.appendChild(item);
        } else {
            inventoryContainer.appendChild(emptyItemButton);
        }

    };
}

// sell the selected item
export async function sell(e: any) {
    const button = e.currentTarget as HTMLButtonElement;
    button.disabled = true;

    const slotIdString = button.dataset.slotId as string;


    // grab the slots id from the item
    let slotId = parseInt(slotIdString, 10);
    let json = { 'slotId': slotId };

    // send the item to be sold to the api

    let result: any = await sendJsonData('/api/user/sellitem', 'POST', json);

    await getInventory();

    button.disabled = false;
}