import "./style.css";
import viteLogo from "/images/vite.svg";
import { getJsonData } from "./toolkit";

document.querySelector<HTMLDivElement>("#app")!.innerHTML = `
  <div>
    Hello world!
    <img src="${viteLogo}" alt="Vite Logo"/>
  </div>
`;

let data = getJsonData("/api/albums");
console.log(data);
