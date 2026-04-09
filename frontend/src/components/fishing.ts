import { sendJsonData } from "./toolkit";
import type { Item } from "./data.model";
import { populateInventory, setInventoryItems } from "./inventory";
import { createHeader } from "./header";

let areaId: string | null = "";
// setup the page
export async function init() {
    const url = new URLSearchParams(window.location.search);

    areaId = url.get('area');
    const header = createHeader();
    document.body.prepend(header);

    // if the area id is null, throw an error
    if (!areaId) {
        // route to the main page
        window.location.replace('/');
    } else {
        document.getElementById('castBtn')?.addEventListener('click', cast);
    }

    await populateInventory()

}

export async function cast() {
    if (areaId) {
        // TODO move this html element formatting logic to a seperate function
        let oldText: string = "";

        const catchDiv = document.getElementById('catchResult') as HTMLDivElement;

        catchDiv.innerHTML = `...`;

        const castBtn = document.getElementById('castBtn') as HTMLButtonElement;

        oldText = castBtn.innerHTML;
        castBtn.innerHTML = `...`;
        castBtn.disabled = true;

        let jsonBody = { "areaId": parseInt(areaId) }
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
                catchDiv.innerHTML = `You caught a ${item.Name}!`;
            }
            castBtn.innerHTML = oldText;
            castBtn.disabled = false;
            await setInventoryItems();

        }
    }
}

// when the window loads, run init
window.addEventListener("load", init);