import React from "react";

export default function Login({ setToken }: any) {
  const login = async () => {
    const res = await fetch("http://localhost:8080/users/login", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ username: "test", password: "test" })
    });
    const data = await res.json();
    if (!data.token) {
      alert("Invalid username/password");
      return;
    }
    setToken(data.token);
  };

  return (
    <div>
      <h2>Login</h2>
      <button onClick={login}>Login</button>
    </div>
  );
}
