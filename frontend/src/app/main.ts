import "./style.css";
import viteLogo from "/images/vite.svg";
import { setupCounter } from "./counter.ts";

document.querySelector<HTMLDivElement>("#app")!.innerHTML = `
  <div>
    Hello world!
    <img src="${viteLogo}" alt="Vite Logo"/>
  </div>
`;

setupCounter(document.querySelector<HTMLButtonElement>("#counter")!);
