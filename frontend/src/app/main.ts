import "./style.css";
import viteLogo from "/images/vite.svg";
import { getJsonData } from "./toolkit";

document.querySelector<HTMLDivElement>("#app")!.innerHTML = `
  <div>
    Hello world!
    <img src="${viteLogo}" alt="Vite Logo"/>
  </div>
`;

getJsonData("http://localhost:8081/users");
