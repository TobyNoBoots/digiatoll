import type { Equipment, EquipmentInventoryItem, Inventory } from "./data.model";
import { getJsonData, sendJsonData } from "./toolkit";

// fetch
let inventoryData: Inventory

// ---------------------- html containers --------------------
// equipment container
const equipmentContainer = document.getElementById('s-equipment-container') as HTMLDivElement;

// equipment template
const equipmentInventoryTemplate = document.getElementById('equipment-inventory-template') as HTMLTemplateElement;


// get the users inventory
export async function getInventory() {
    let result: any = await getJsonData('/api/user/getinventory');
    let inventoryData: Inventory = result;

    return inventoryData;
}

// ----------------------- template cloning logic ----------------
export function constructEquipmentInventory(equipment: Equipment, equipmentUuid: string) {
    // equipment inventory template
    const equipmentInventoryTemplateClone = equipmentInventoryTemplate.content.cloneNode(true) as DocumentFragment;

    // get each element
    const equipmentInventoryDiv = equipmentInventoryTemplateClone.querySelector('div') as HTMLDivElement;

    const equipmentInventoryParagraph = equipmentInventoryTemplateClone.querySelector('p') as HTMLParagraphElement;

    const equipmentInventoryImg = equipmentInventoryTemplateClone.querySelector('img') as HTMLImageElement;

    const equipmentInventoryButton = equipmentInventoryTemplateClone.querySelector('button') as HTMLButtonElement;

    equipmentInventoryDiv.id = equipment.Id.toString();

    equipmentInventoryParagraph.id = equipment.Id.toString();

    equipmentInventoryImg.id = equipment.Id.toString();
    equipmentInventoryImg.src = `/images/${equipment.Sprite}.png`;

    equipmentInventoryButton.id = equipment.Id.toString();

    // EQUIPMENT UUID
    equipmentInventoryButton.dataset.equipmentUuid = equipmentUuid;

    equipmentInventoryButton.addEventListener("click", (e: any) => equip(e));

    equipmentContainer.appendChild(equipmentInventoryDiv);
}

export async function setInventoryItems() {
    let inventoryData = await getInventory();

    let inventoryItems = inventoryData.InventoryItems;

    // construct an empty placeholder inventory
    const inventory = new Array(25).fill(null);

    // construct the inventory container
    const inventoryContainer = document.getElementById("s-inventory-container") as HTMLElement;

    // construct the currency element
    const currencyContainer = document.getElementById('s-currency') as HTMLParagraphElement;

    // reset the divs
    inventoryContainer.innerHTML = "";
    currencyContainer.innerHTML = "";

    currencyContainer.innerHTML = `Clams: ${inventoryData.Clams.toString()}`;

    if (inventoryItems != null) {
        for (const slot of inventoryItems) {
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

// set the inventory equipment
export async function setInventoryEquipment() {
    let inventoryData = await getInventory();
    let equipmentItems: EquipmentInventoryItem[] = inventoryData.EquipmentItems;

    if (equipmentItems && equipmentItems.length > 0)
        for (const equipmentItem of equipmentItems) {
            let equipmentUuid = equipmentItem.Uuid;
            constructEquipmentInventory(equipmentItem.Equipment, equipmentUuid);
        }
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

    await setInventoryItems();

    button.disabled = false;
}

// equip selected item
export async function equip(e: any) {
    const button = e.currentTarget as HTMLButtonElement;
    button.disabled = true;

    // send the item to be equipped
    let equipmentUuid = button.dataset.equipmentUuid as string;;
    let json = { 'equipmentUuid': equipmentUuid };
    console.log(equipmentUuid);

    // send the item to be sold to the api
    let result: any = await sendJsonData('/api/user/equipequipment', 'POST', json);

    button.disabled = false;
}

export async function populateInventory() {
    inventoryData = await getInventory();
    await setInventoryItems();
    await setInventoryEquipment();
}