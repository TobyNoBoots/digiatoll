import type { Area } from "./data.model";
import { getJsonData } from "./toolkit";
import { createHeader } from "./header";
import { Spinner } from "spin.js";
const target = document.getElementById('spinner') as HTMLDivElement;

const opts = {
    lines: 12,
    length: 7,
    width: 5,
    radius: 10,
    color: '#000',
};
const spinner = new Spinner(opts).spin(target);

export async function init() {
    let userLvlInfo = await getJsonData("/api/user/exp");

    const header = createHeader();
    document.body.prepend(header);

    // grab the JSON data for the areas
    let result: any = await getJsonData("/api/getAreas");

    let areaArray: Area[] = result;

    const areaContainer: HTMLElement | null = document.getElementById("s-area-container");

    areaArray.forEach(area => {
        // construct the item container
        const divTag: HTMLDivElement = document.createElement('div');
        divTag.id = "area-item";

        // construct the area image
        const imgTag: HTMLImageElement = document.createElement('img');

        imgTag.src = `/images/area/${area.Sprite}`

        // construct the anchor elements to take you
        //  to each area
        const aTag: HTMLAnchorElement = document.createElement('a');


        aTag.href = `/page/catch/?area=${area.Id}`;
        aTag.title = area.Description;

        // construct the buttons that go inside the anchor elements
        const button: HTMLButtonElement = document.createElement('button');
        button.id = `${area.Id}`;
        button.textContent = area.Name;

        if (userLvlInfo.lvl < area.ReqLvl) {
            button.textContent = `Locked (Lvl: ${area.ReqLvl})`;

            button.disabled = true;
        }

        aTag.appendChild(button);

        divTag.appendChild(imgTag);
        divTag.appendChild(aTag);



        // if the areaContainer div exists, append our elements to it, if not, console log an error
        if (areaContainer) {
            areaContainer.appendChild(divTag);
        } else {
            console.error(`Error! >> Couldn't find an element with the ID '#s-area-container'`)
        }

    });

    document.getElementById('overlay')!.style.display = 'none';
    spinner.stop()
}


// when the window loads, run init
window.addEventListener("load", init);
