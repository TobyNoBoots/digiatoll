import { getJsonData, sendJsonData } from "./toolkit";
import type { Area, Inventory, Item } from "./data.model";
import { getInventory, getLoadedInventory, populateInventory, setInventoryItems } from "./inventory";
import { createHeader } from "./header";

import { Spinner } from "spin.js";
import { getExp, setExp } from "./exp";
const target = document.getElementById('spinner') as HTMLDivElement;

const opts = {
    lines: 12,
    length: 7,
    width: 5,
    radius: 10,
    color: '#000',
};
const spinner = new Spinner(opts).spin(target);

// ---------------------- html containers --------------------
// area header template
const areaHeaderTemplate = document.getElementById('area-header-template') as HTMLTemplateElement;

// area header container
const areaHeaderContainer = document.getElementById('s-area-header') as HTMLDivElement;

let userInventory: Inventory;

let areaId: number;
// setup the page
export async function init() {
    const url = new URLSearchParams(window.location.search);

    let areaIdString = url.get('area') as string;

    areaId = parseInt(areaIdString);

    // grab the areas
    let result: any = await getJsonData("/api/getAreas");
    let userLvlInfo: any = await getJsonData("/api/user/exp");

    let currentLvl: number = userLvlInfo.lvl;


    let areaList: Array<Area> = result;


    const header = createHeader();
    document.body.prepend(header);

    // if the area id is null, if the area id doesnt exist or if the users level isn't high enough, route the user back to the area select
    if (!areaId || areaId > areaList.length || userLvlInfo.lvl < areaList[areaId - 1].ReqLvl) {
        // route to the area select
        window.location.replace('/page/areaSelect/');
    } else {
        document.getElementById('castBtn')?.addEventListener('click', cast);
    }

    let areaName: string = areaList[areaId - 1].Name;

    constructAreaHeader(areaName);

    await populateInventory()
    await setExp();
    document.getElementById('overlay')!.style.display = 'none';
    spinner.stop();

}

export async function cast() {
    let oldText: string = "";

    const catchDiv = document.getElementById('catchResult') as HTMLDivElement;

    catchDiv.innerHTML = `...`;

    const castBtn = document.getElementById('castBtn') as HTMLButtonElement;

    oldText = castBtn.innerHTML;
    castBtn.innerHTML = `...`;
    castBtn.disabled = true;

    userInventory = getLoadedInventory();

    if (userInventory.InventoryItems && userInventory.InventoryItems.length >= 25) {
        castBtn.innerHTML = oldText;
        castBtn.disabled = false;
        catchDiv.innerHTML = `Inventory Full!`;
        return
    }

    let equippedRodStat: number = userInventory.EquippedRodStat;

    let jsonBody = { "areaId": areaId, "rod": equippedRodStat }
    let result: any = await sendJsonData('/api/cast/', "POST", jsonBody);

    if (result.error) {
        catchDiv.innerHTML = `Whoops! Something went wrong...`;
    } else {
        // construct the item from the result
        let item: Item = result;

        // if we catch nothing...
        if (item.ItemType == -1) {
            catchDiv.innerHTML = `You didn't catch anything`;
        } else {
            catchDiv.innerHTML = `You caught ${item.Name}!`;
        }
        castBtn.innerHTML = oldText;
        castBtn.disabled = false;
        await getInventory();

        await setInventoryItems();
        await setExp();
    }
}

// build the area header
export function constructAreaHeader(areaName: string) {
    // area header template
    const areaHeaderTemplateClone = areaHeaderTemplate.content.cloneNode(true) as DocumentFragment;

    const areaHeaderHeader = areaHeaderTemplateClone.querySelector("h1") as HTMLHeadingElement

    areaHeaderHeader.innerHTML = `${areaName}`

    areaHeaderContainer.appendChild(areaHeaderHeader);

}

// when the window loads, run init
window.addEventListener("load", init);