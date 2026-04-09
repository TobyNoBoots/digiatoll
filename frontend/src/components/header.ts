import { getJsonData } from "./toolkit";

// logged on check
// returns a username if the user is logged in, otherwise return null
export async function loginCheck(): Promise<string | null> {
    let result: any = await getJsonData("/api/user/whoami");

    // if user is logged in
    if (result.user != null) {
        return result.user
    } else {
        return null
    }
}

// set the user info
export async function setGreeting() {
    let username = await loginCheck();

    if (username == null) {
        window.location.replace('/');
    }

    let navigationDiv = document.getElementById("s-header-navigation") as HTMLDivElement;

    // if user is logged in
    if (username != null) {
        let greetingDiv = document.getElementById("s-greeting") as HTMLDivElement;
        navigationDiv.innerHTML = `
        <a href="/page/account/areaSelect/">Area Select</a>
        <a href="/page/shop/">Shop</a>
        <a href="/page/account/signOut/">Logout</a>
        `

        greetingDiv.innerHTML = `Welcome, ${username}!`;
    } else {
        navigationDiv.innerHTML = `
        <a href="/page/account/signIn/">Sign in</a>
        <a href="/page/account/signUp/">Sign up</a>
        `
    }
}

// create the navigation header
export function createHeader(): HTMLElement {
    const header = document.createElement("header");
    header.className = "site-header";

    header.innerHTML = `
    <nav class="g-header">
      <h1>digiatoll</h1>
      <div id="s-container">
      <div id="s-greeting"></div>
      <div id="s-header-navigation"></div>
      <div>
    </nav>
  `;

    setGreeting();
    return header;
}