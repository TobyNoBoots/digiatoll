let level = 1;

let baseExp = 10;

let rate = 1.1;

let maxLevel = 100;


export function calculateExp() {

    for (level; level < maxLevel; level++) {

        let toNextLevel = Math.floor(baseExp * (rate) ** (level - 1));
        console.log(`Level: ${level} - to next level: ${toNextLevel}`);
    }
}

calculateExp();