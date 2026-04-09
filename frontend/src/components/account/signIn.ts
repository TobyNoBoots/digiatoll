import { sendJsonData } from "../toolkit";

export function init() {
    // specify the form data elements
    const form = document.getElementById('s-account-form') as HTMLFormElement;
    const submitButton = document.getElementById('submit') as HTMLButtonElement;
    const registerButton = document.getElementById('register') as HTMLButtonElement;
    const verdictDiv = document.getElementById('verdict') as HTMLDivElement;

    let verdict = "";

    // event listener for the submit button
    form.addEventListener('submit', async (e: Event) => {
        e.preventDefault();

        // grab the form data
        const formData = new FormData(form);
        const username = formData.get('username');
        const password = formData.get('password');

        // construct the json data from the form data
        const jsonData = { username: username, password: password };

        submitButton.disabled = true;
        submitButton.textContent = "Signing in...";

        // send the form data
        try {
            const response: any = await sendJsonData("/api/user/signin", "POST", jsonData)

            console.log(response);


            if (!response.error) {
                verdict = "Success!";
                verdictDiv.style.color = "green";
                form.reset();
                window.location.href = '/';
            }

        } catch (error) {
            console.log(error);
            verdict = "Incorrect username or password";
            verdictDiv.style.color = "red";


        } finally {
            submitButton.disabled = false;
            submitButton.textContent = "Sign in";
            verdictDiv.innerHTML = verdict;
            verdictDiv.style.display = "flex";
        }
    });

    registerButton.addEventListener('click', (e: Event) => {
        e.preventDefault();
        window.location.replace('/page/account/signUp/');

    });

}

init();