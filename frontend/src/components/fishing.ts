// TODO: Refactor the handling of event listeners (adding and removing them), the isCasting state and the interval removing/stopping to be more streamlined. Currently it is confusing as heck. (try and get removing them all into one singular function...?)

import { getJsonData, sendJsonData } from "./toolkit";
import type { Area, Inventory, Item } from "./data.model";
import { getInventory, getLoadedInventory, populateInventory, setInventoryEquipment, setInventoryItems } from "./inventory";
import { createHeader } from "./header";
import { Spinner } from "spin.js";
import { setExp } from "./exp";
import { Howl } from 'howler';

const target = document.getElementById('spinner') as HTMLDivElement;

const opts = {
    lines: 12,
    length: 7,
    width: 5,
    radius: 10,
    color: '#000',
};

const spinner = new Spinner(opts).spin(target);

// ============= sounds ===============

let smallSplash = new Howl({
    src: ['/sounds/small_splash.wav']
}
)

let hookedAlert = new Howl({
    src: ['/sounds/hooked_alert.wav'],
    volume: 0.5
}
)

let reelSound = new Howl({
    src: ['/sounds/reel.wav'],
}
)

let castSound = new Howl({
    src: ['/sounds/cast.wav']
}
)

let treasure = new Howl({
    src: ['/sounds/treasure.wav']
}
)

let bubble = new Howl({
    src: ['/sounds/bubble.wav']
}
)
// ---------------------- html containers --------------------
// area header template
const areaHeaderTemplate = document.getElementById('area-header-template') as HTMLTemplateElement;

// area header container
const areaHeaderContainer = document.getElementById('s-area-header') as HTMLDivElement;

const castBtn = document.getElementById('castBtn') as HTMLButtonElement;

const catchDiv = document.getElementById('catchResult') as HTMLDivElement;

let userInventory: Inventory;
let oldText: string = "";
let rollIntervalId: number | null = null;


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
    userInventory = getLoadedInventory();

    await setExp();
    document.getElementById('overlay')!.style.display = 'none';
    spinner.stop();

}

export async function cast() {
    if (isCast) return;
    isCast = true;

    // stop the cancel reel sound if its playing
    if (reelSound.playing()) {
        reelSound.stop();
    }

    castSound.play();
    catchDiv.innerHTML = `Wait for a bite then reel in the line!`;

    oldText = castBtn.innerHTML;
    castBtn.innerHTML = `Reel in`;
    // castBtn.disabled = true;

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

let isCast: boolean = false;
let roll: number = 0

// when cast is clicked
export function waitForBite(stat: number) {
    castBtn.removeEventListener("click", cancelFishing);
    castBtn.addEventListener("click", cancelFishing, { once: true });

    // the range of numbers that can be rolled
    let chance: number = 10

    let catchRate = stat * 10;

    // get a random number within the range specified
    // we will roll against this
    let randomNumber: number = Math.floor(Math.random() * chance);


    // roll the number repeatedly until we get a match
    rollIntervalId = setInterval(function () {
        roll = Math.floor(Math.random() * chance);

        if (roll === randomNumber && isCast) {
            castBtn.removeEventListener("click", cancelFishing);


            castBtn.disabled = false;
            castBtn.innerHTML = "Reel it in!";
            catchDiv.innerHTML = "Something is on the line!";

            clearInterval(rollIntervalId!);
            rollIntervalId = null;

            // set up the event handler for reeling in the fish here
            // this way, we can cancel it using 'removeEventListener' in the gotAway function
            const reelHandler = () => reel(stat, missTimerId);

            castBtn.removeEventListener("click", reelHandler);
            castBtn.addEventListener("click", reelHandler, { once: true });

            hookedAlert.play();


            // window of time the user has to click the reel in
            let missTimerId = setTimeout(function () {
                // remove the reel event listener
                castBtn.removeEventListener("click", reelHandler);

                gotAway();

            }, 2000);

        } else if ((roll == randomNumber - 1 || roll == randomNumber + 1) && isCast) {
            smallSplash.play();
        } else if (!isCast) {
            if (rollIntervalId !== null) {
                clearInterval(rollIntervalId);
            }

            return
        }
    }, 1000 - catchRate)

}

export async function reel(equippedRodStat: number, missTimerId: number) {
    reelSound.play();
    clearTimeout(missTimerId);
    castBtn.innerHTML = `...`;
    castBtn.disabled = true;

    let jsonBody = { "areaId": areaId, "rodStat": equippedRodStat, "rodUuid": userInventory.EquippedRodUuid }
    let result: any = await sendJsonData('/api/cast/', "POST", jsonBody);

    if (result.error) {
        catchDiv.innerHTML = `Whoops! Something went wrong...`;
        reelSound.stop();
    } else {
        // construct the item from the result
        let item: Item = result;

        catchDiv.innerHTML = `You caught ${item.Name}!`;

        if (item.ItemType == 2) {
            treasure.play();
        } else {
            bubble.play();
        }


        castBtn.innerHTML = "Cast rod";
        castBtn.disabled = false;
        await getInventory();


        await setInventoryItems();
        await setInventoryEquipment();


        await setExp();
        castBtn.removeEventListener("click", cast);
        castBtn.addEventListener("click", cast, { once: true });

        isCast = false;
        reelSound.stop();
    }
}

export function gotAway() {
    if (rollIntervalId !== null) {
        clearInterval(rollIntervalId);
    }
    isCast = false;
    catchDiv.innerHTML = `It got away!`;

    castBtn.innerHTML = "Cast rod";
    castBtn.disabled = false;

    castBtn.removeEventListener("click", cast);
    castBtn.addEventListener("click", cast, { once: true });
}

export function cancelFishing() {
    if (rollIntervalId !== null) {
        clearInterval(rollIntervalId);
    }
    isCast = false;
    reelSound.play();

    castBtn.innerHTML = "Cast rod";
    castBtn.disabled = false;

    castBtn.removeEventListener("click", cast);
    castBtn.addEventListener("click", cast, { once: true });

    catchDiv.innerHTML = `No bite`;


    setTimeout(function () {
        if (reelSound.playing()) {
            reelSound.stop();
        }
    }, 1000)

}


// when the window loads, run init
window.addEventListener("load", init);