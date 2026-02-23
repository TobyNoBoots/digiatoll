import { sendJsonData } from "./components/toolkit";
import type { Item } from "./components/data.model";

export async function cast() {
    let jsonBody = { "areaId": 1 }
    let result = await sendJsonData('/api/cast/', "POST", jsonBody);
    // construct the item from the result
    let item: Item = result;

    let catchDiv = document.getElementById('catchResult');

    if (catchDiv) {
        catchDiv.innerHTML = `You caught a ${item.Name}`
    }
}

document.getElementById('castBtn')?.addEventListener('click', cast);