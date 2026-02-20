import "./style.css";
import viteLogo from "/images/vite.svg";

function addFish() {
  alert("wired up!");
}

function goBack() {

  document.querySelector<HTMLDivElement>("#app")!.innerHTML = addFishablesForm();
  document.getElementById("testBtn")?.addEventListener("click", switchView);


}

function switchView() {
  document.querySelector<HTMLDivElement>("#app")!.innerHTML = `
    <p>Test<p>
    <button type="button" id="testBtn"> go back </button>
    `;

  document.getElementById("testBtn")?.addEventListener("click", goBack);

}



document.querySelector<HTMLDivElement>("#app")!.innerHTML = addFishablesForm();

function addFishablesForm() {
  const html: string = `
    <div id="p-addfishables">
  
    <p>Main Page</p>
    <a href="/test/">Test</a>
    <img src="${viteLogo}" alt="Vite Logo"/>

    <h2> Add Fishable <h2>

    <form id="s-fishable-form">
      <label for="name"> Name </label>
      <input type="text" id="name"></input>
      <label for="type"> Type </label>
      <select id="type">
        <option value="0"> Trash </option>
        <option value="1"> Fish </option>
        <option value="2"> Treasure </option>
        <option value="3"> Equipment </option>
      </select>
      <label for="description"> Description </label>
      <textarea id="description"></textarea>
      <label for="art"> Art </label>
      <input id="art" type="file"></input>
      <label for="area"> Area </label>
      <select id="area">
        <option value="0"> The Bathlands (bathtub theme) </option>
        <option value="1"> Candy Mountain (candy theme) </option>
        <option value="2"> Drip-Feed Falls (cafe theme) </option>
      <select>
      <button type="button" id="submitBtn">Submit</button>
      <button type="button" id="testBtn">Switch View</button>
      </form>

    </div>
`;

  return html;
}

// add the event listeners after the dom loads
document.getElementById("submitBtn")?.addEventListener("click", addFish);

document.getElementById("testBtn")?.addEventListener("click", switchView);
