import type { Equipment, Inventory } from "./data.model";
import { createHeader } from "./header";
import { getJsonData, sendJsonData } from "./toolkit";

// grab the shop container from the dom
const shopContainer = document.getElementById('s-shop-container') as HTMLDivElement;

// grab the wallet element from the dom
const walletElement = document.getElementById('s-currency') as HTMLParagraphElement;


// grab the item template from the dom
const shopItemTemplate = document.getElementById('shop-item') as HTMLTemplateElement;

// construct the equipment elements
export function constructEquipment(equipment: Equipment) {
    // edit the shop item template to reflect the equipment info
    const shopItemTemplateClone = shopItemTemplate.content.cloneNode(true) as DocumentFragment;

    // seperate each element
    const shopItemDiv = shopItemTemplateClone.querySelector('div') as HTMLDivElement;

    const shopItemParagraph = shopItemTemplateClone.querySelector('p') as HTMLParagraphElement;

    const shopItemImg = shopItemTemplateClone.querySelector('img') as HTMLImageElement;

    const shopItemButton = shopItemTemplateClone.querySelector('button') as HTMLButtonElement;

    // edit each element
    // main div
    shopItemDiv.id = `shop-item-${equipment.Id.toString()}`;

    // paragraph
    shopItemParagraph.id = equipment.Id.toString();
    shopItemParagraph.innerHTML = `${equipment.Name} Cost: ${equipment.BuyPrice}`;

    // image
    shopItemImg.id = equipment.Id.toString();
    shopItemImg.src = `/images/${equipment.Sprite}.png`;

    // anchor (buy button)
    shopItemButton.id = equipment.Id.toString();
    shopItemButton.addEventListener("click", (e: any) => buy(e));

    shopContainer.appendChild(shopItemDiv);
}

// buy item
export async function buy(e: any) {
    e.preventDefault();
    let itemId: number = parseInt(e.target.id);
    let json = { 'equipmentId': itemId };

    // send the item to be bought to the api
    let result: any = await sendJsonData('/api/user/buyequipment', 'POST', json);

    setCurrency();

}

export async function setCurrency() {
    let response = await getJsonData('/api/user/getinventory');

    let inventory: Inventory = response;

    if (inventory != null) {
        walletElement.innerHTML = `Clams: ${inventory.Clams}`;
    }
}


// set the shop stock
export async function setStock() {
    // get the stock from the api
    const response: any = await getJsonData('/api/shop/stock');

    let shopStock: Equipment[] = response.stock;

    // get the stock from the json response
    if (shopStock != null) {
        // loop through each equipment item in the stock
        for (const equipment of shopStock) {
            constructEquipment(equipment);
        }
    }
}

// set the users equipment
export async function setEquipment() {
    const response: any = await getJsonData('/api/user/getequipmentinventory');

    console.log(response);
}

export async function equipItem() {

}

// initial function
export function init() {
    const header = createHeader();
    document.body.prepend(header);
    setCurrency();
    setStock();
    setEquipment();
}

init();