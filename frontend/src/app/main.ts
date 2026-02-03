import "./style.css";
import viteLogo from "/images/vite.svg";

function addFish() {
    alert("wired up!");
}


document.querySelector<HTMLDivElement>("#app")!.innerHTML = `
    <div id="p-main">

    <p>Main Page</p>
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
      </form>

    </div>
`;
// add the event listeners after the dom loads

document.getElementById("submitBtn")?.addEventListener("click", addFish);