import { getJsonData } from "../toolkit";

export async function signOut() {
    let result = await getJsonData("/api/user/signout");

    console.log(result);
    window.location.replace("/");
}

signOut();

