import { getJsonData } from "./components/toolkit";

export async function cast() {
    // let data: any = await getJsonData('/api');
    // console.log(data);
    let result = await getJsonData('/api/cast/');
    console.log(result);
}

document.getElementById('castBtn')?.addEventListener('click', cast);