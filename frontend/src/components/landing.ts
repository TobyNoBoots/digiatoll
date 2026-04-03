import { loginCheck } from "./header";

export async function init() {
    let loggedIn = await loginCheck();

    if (loggedIn != null) {
        window.location.replace("/page/area-select/");
    }

}

// when the window loads, run init
window.addEventListener("load", init);