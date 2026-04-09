// a toolkit file for basic functions I may need throughout the app

// fetch the json data
export async function getJsonData(url: string) {
  // try to catch the response
  try {
    const response: Response = await fetch(url, {
      credentials: "include"
    }); const data: any = await response.json();
    return data;
    // if we get an error, return null
  } catch (error: any) {
    return error;
  }
}

// send json data
export async function sendJsonData(url: string, method: string, JSONBody: any) {
  const response: Response = await fetch(
    // define the fetch information here
    url, {
    method: method,
    body: JSON.stringify(JSONBody),
    headers: {
      "Content-Type": "application/json",
    },
    credentials: "include",
  });

  const data: any = await response.json();

  if (!response.ok) {
    // Throw an error with the message from the backend
    throw new Error(data.error || `HTTP error! status: ${response.status}`);
  }

  return data;
}