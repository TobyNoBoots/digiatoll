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

    // =========== progress bar styling ========

    // calculate percentage
    let percentage: number = 0;

    // remainder / current exp
    percentage = exp / toNextLvl;

    // percentage * 100
    percentage = Math.floor(percentage * 100);


    // progress reset the class list
    progressBar.classList.remove("low", "medium", "high");

    // add either "low", "mid", or "high" to the progress bars class. this will let the CSS sheet style it accordingly
    if (percentage <= 25) {
        progressBar.classList.add('low');
    } else if (percentage <= 50) {
        progressBar.classList.add('mid');
    } else {
        progressBar.classList.add('high');
    }

}