import type { Area } from "./components/data.model";
import { getJsonData } from "./components/toolkit";


// set the user info
export async function setGreeting() {
    let result: any = await getJsonData("/api/user/whoami");

    if (result.user != null) {
        let username = result.user;
        let greetingDiv = document.getElementById("s-greeting") as HTMLDivElement;

        greetingDiv.innerHTML = `Welcome, ${username}!`;
    }
}

export async function init() {
    // grab the JSON data for the areas
    let result: any = await getJsonData("/api/getAreas");

    let areaArray: Area[] = result;

    const areaContainer: HTMLElement | null = document.getElementById("s-area-container");

    areaArray.forEach(area => {
        // construct the anchor elements to take you to each area
        const aTag: HTMLAnchorElement = document.createElement('a');

        aTag.href = `/page/catch/?area=${area.Id}`;
        aTag.title = area.Description;

        // construct the buttons that go inside the anchor elements
        const button: HTMLButtonElement = document.createElement('button');
        button.id = `${area.Id}`;
        button.textContent = area.Name;

        aTag.appendChild(button);

        // if the areaContainer div exists, append our elements to it, if not, console log an error
        if (areaContainer) {
            areaContainer.appendChild(aTag);
        } else {
            console.error(`Error! >> Couldn't find an element with the ID '#s-area-container'`)
        }

    });

    setGreeting();

}


// when the window loads, run init
window.addEventListener("load", init);
