import { sendJsonData } from "./toolkit";
import type { Item } from "./data.model";

let areaId: string | null = "";

// setup the page
export function init() {
    const url = new URLSearchParams(window.location.search);

    areaId = url.get('area');

    // if the area id is null, throw an error
    if (!areaId) {
        // route to the main page
        window.location.replace('/');
    } else {
        document.getElementById('castBtn')?.addEventListener('click', cast);
    }
}

export async function cast() {
    if (areaId) {
        let jsonBody = { "areaId": parseInt(areaId) }
        let result: any = await sendJsonData('/api/cast/', "POST", jsonBody);

        let catchDiv: HTMLElement | null = document.getElementById('catchResult');


        if (result.error) {
            if (catchDiv) {
                catchDiv.innerHTML = `Whoops! Something went wrong...`
            }
        } else {
            // construct the item from the result
            let item: Item = result;

            if (catchDiv) {
                catchDiv.innerHTML = `You caught a ${item.Name}!`
            }
        }
    }
}

// when the window loads, run init
window.addEventListener("load", init);