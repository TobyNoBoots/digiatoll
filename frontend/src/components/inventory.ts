import type { EquipmentInventoryItem, Inventory } from "./data.model";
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
    inventoryData = result;

    return inventoryData;
}

// ----------------------- template cloning logic ----------------
export function constructEquipmentInventory(equipmentItems: EquipmentInventoryItem[]) {
    // equipment inventory template
    const equipmentInventoryTemplateClone = equipmentInventoryTemplate.content.cloneNode(true) as DocumentFragment;

    // get each element
    const equipmentInventoryParagraph = equipmentInventoryTemplateClone.querySelector('p') as HTMLParagraphElement;

    equipmentInventoryParagraph.innerHTML = 'Currently Equipped';
    const equipmentInventoryImage = equipmentInventoryTemplateClone.querySelector('img') as HTMLImageElement;

    const equipmentInventoryDurability = equipmentInventoryTemplateClone.getElementById('durability') as HTMLImageElement;

    const equipmentInventorySelect = equipmentInventoryTemplateClone.querySelector('select') as HTMLSelectElement;
    equipmentContainer.innerHTML = '';

    const equipmentInventoryOptionTemplate = equipmentInventoryTemplateClone.querySelector('option') as HTMLOptionElement;

    equipmentInventoryOptionTemplate.innerHTML = 'Bare Hands';
    equipmentInventoryOptionTemplate.id = 'Bare Hands';

    let matched = false;

    for (const equipmentItem of equipmentItems) {

        const equipmentInventoryOption = equipmentInventoryOptionTemplate.cloneNode(true) as HTMLOptionElement;

        equipmentInventoryOption.id = equipmentItem.Equipment.Id.toString();
        equipmentInventoryOption.value = equipmentItem.Uuid;

        equipmentInventoryOption.innerHTML = equipmentItem.Equipment.Name;


        // select the option if the item is currently equipped
        if (inventoryData.EquippedRodUuid == equipmentItem.Uuid) {
            equipmentInventoryImage.src = `/images/${equipmentItem.Equipment.Sprite}.png`;
            equipmentInventoryDurability.innerHTML = `Durability: ${equipmentItem.Equipment.Durability - equipmentItem.Uses}/${equipmentItem.Equipment.Durability}`
            equipmentInventoryOption.selected = true;
            matched = true;
        }

        equipmentInventoryOption.dataset.equipmentUuid = equipmentItem.Uuid;
        equipmentInventorySelect.appendChild(equipmentInventoryOption);
    }

    if (!matched) {
        equipmentInventorySelect.selectedIndex = 0;
        equipmentInventoryImage.src = `/images/barehands.png`;
    }

    if (equipmentInventorySelect.dataset.listenerAttached !== "true") {
        equipmentInventorySelect.addEventListener("change", (e: any) => equip(e));
        equipmentInventorySelect.dataset.listenerAttached = "true";
    }

    equipmentContainer.appendChild(equipmentInventoryTemplateClone);
}

export async function setInventoryItems() {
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

            itemImage.src = `/images/items/fish/${slot.Item.Sprite}.png`;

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
        emptyItemImage.src = "/images/trans.png"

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
    let equipmentItems: EquipmentInventoryItem[] = inventoryData.EquipmentItems;

    constructEquipmentInventory(equipmentItems || []);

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
    await sendJsonData('/api/user/sellitem', 'POST', json);

    await getInventory();
    await setInventoryItems();

    button.disabled = false;
}

// equip selected item
export async function equip(e: any) {
    const select = e.target as HTMLSelectElement;


    // if index 0 is selected, unequip the item
    if (select.selectedIndex == 0) {
        await getJsonData('/api/user/unequipequipment');

        await getInventory();
        await setInventoryEquipment();

    } else {

        // send the item to be equipped
        let equipmentUuid = select.value as string;
        let json = { 'equipmentUuid': equipmentUuid };

        await sendJsonData('/api/user/equipequipment', 'POST', json);

        await getInventory();
        await setInventoryEquipment();
    }
}

export async function populateInventory() {
    inventoryData = await getInventory();
    setInventoryItems();
    setInventoryEquipment();
}

export function getLoadedInventory() {
    return inventoryData;
}