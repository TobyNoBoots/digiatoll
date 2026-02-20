// a toolkit file for basic functions I may need throughout the app

// get json data without sending a body
export async function getJsonData(url: string) {
  await fetch(url)
    .then((response) => response.json())
    .then((data) => console.log(data))
    .catch((error) => console.error("Error", error));
}
