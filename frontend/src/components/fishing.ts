import { getJsonData, sendJsonData } from "./toolkit";
import type { Area, Inventory, Item } from "./data.model";
import { getInventory, getLoadedInventory, populateInventory, setInventoryItems } from "./inventory";
import { createHeader } from "./header";

import { Spinner } from "spin.js";
import { setExp } from "./exp";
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

const castBtn = document.getElementById('castBtn') as HTMLButtonElement;

const catchDiv = document.getElementById('catchResult') as HTMLDivElement;

let userInventory: Inventory;
let oldText: string = "";


let areaId: number;
// setup the page
export async function init() {
    const url = new URLSearchParams(window.location.search);

    let areaIdString = url.get('area') as string;

    areaId = parseInt(areaIdString);

    // grab the areas
    let result: any = await getJsonData("/api/getAreas");
    let userLvlInfo: any = await getJsonData("/api/user/exp");


    let areaList: Array<Area> = result;


    const header = createHeader();
    document.body.prepend(header);

    // if the area id is null, if the area id doesnt exist or if the users level isn't high enough, route the user back to the area select
    if (!areaId || areaId > areaList.length || userLvlInfo.lvl < areaList[areaId - 1].ReqLvl) {
        // route to the area select
        window.location.replace('/page/areaSelect/');
    } else {
        document.getElementById('castBtn')?.addEventListener('click', cast, { once: true });
    }

    let areaName: string = areaList[areaId - 1].Name;

    constructAreaHeader(areaName);

    await populateInventory()
    await setExp();
    document.getElementById('overlay')!.style.display = 'none';
    spinner.stop();

}

export async function cast() {

    catchDiv.innerHTML = `...`;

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

    waitForBite(equippedRodStat);

}

// build the area header
export function constructAreaHeader(areaName: string) {
    // area header template
    const areaHeaderTemplateClone = areaHeaderTemplate.content.cloneNode(true) as DocumentFragment;

    const areaHeaderHeader = areaHeaderTemplateClone.querySelector("h1") as HTMLHeadingElement

    areaHeaderHeader.innerHTML = `${areaName}`

    areaHeaderContainer.appendChild(areaHeaderHeader);

}


// ============ mini game ==========

let hooked: boolean = false;
let roll: number = 0

// when cast is clicked
export function waitForBite(stat: number) {
    // the range of numbers that can be rolled
    let chance: number = 10

    let catchRate = stat * 10;

    // get a random number within the range specified
    // we will roll against this
    let randomNumber: number = Math.floor(Math.random() * chance);

    // roll the number repeatedly until we get a match
    const rollInterval = setInterval(function () {
        roll = Math.floor(Math.random() * chance);

        if (roll === randomNumber) {
            hooked = true;
            console.log("hooked!");
            castBtn.disabled = false;
            castBtn.innerHTML = "Reel it in!";
            catchDiv.innerHTML = "Hooked!"
            clearInterval(rollInterval);

            // set up the event handler for reeling in the fish here
            // this way, we can cancel it using 'removeEventListener' in the gotAway function
            const reelHandler = () => reel(stat, missTimerId);

            castBtn.addEventListener("click", reelHandler, { once: true });

            // window of time the user has to click the reel in
            let missTimerId = setTimeout(function () {
                // remove the reel event listener
                castBtn.removeEventListener("click", reelHandler);

                gotAway();

            }, 1000);

        } else {
            console.log("no good");
        }

    }, 1000 - catchRate)

}

export async function reel(equippedRodStat: number, missTimerId: number) {
    clearTimeout(missTimerId);
    castBtn.innerHTML = `...`;
    castBtn.disabled = true;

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
        castBtn.innerHTML = "Cast rod";
        castBtn.disabled = false;
        await getInventory();

        await setInventoryItems();
        await setExp();
        castBtn.addEventListener("click", () => { cast() }, { once: true });
    }
}

export function gotAway() {
    catchDiv.innerHTML = `It got away!`;

    castBtn.innerHTML = "Cast rod";
    castBtn.disabled = false;
    castBtn.addEventListener("click", () => { cast() }, { once: true });
}


// when the window loads, run init
window.addEventListener("load", init);