import { getJsonData } from "./toolkit";
let baseExp = 10;

let rate = 1.1;

// let maxLevel = 100;


export function calculateExp(lvl: number) {

    let toNextLevel = Math.floor(baseExp * (rate) ** (lvl - 1));

    return toNextLevel;

}

export async function getExp() {
    const expLvlToNext: Array<number> = [];
    let response: any = await getJsonData("/api/user/exp");

    let exp: number = response.exp;
    let lvl: number = response.lvl;

    let toNextLvl: number = calculateExp(lvl);

    expLvlToNext.push(exp);
    expLvlToNext.push(lvl);
    expLvlToNext.push(toNextLvl);

    return expLvlToNext;
}

export async function setExp() {
    // get the users exp from the array
    let expLvlToNext: Array<number> = await getExp();

    let exp = expLvlToNext[0];
    let lvl = expLvlToNext[1];
    let toNextLvl = expLvlToNext[2];

    let progressBar = document.getElementById('exp-progress-bar') as HTMLProgressElement;

    let lvlParagraph = document.getElementById('lvl') as HTMLParagraphElement;

    let expParagraph = document.getElementById('exp') as HTMLParagraphElement;

    progressBar.max = toNextLvl;
    progressBar.value = exp;

    lvlParagraph.innerHTML = `Current Level: ${lvl}`;
    expParagraph.innerHTML = `Exp: ${exp}/${toNextLvl}`;

}