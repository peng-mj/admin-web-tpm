import { fetchUtils } from "react-admin";
import simpleRestProvider from "ra-data-simple-rest";

const API_URL = import.meta.env.VITE_API_URL || "http://localhost:8080";

const httpClient = (url: string, options: any = {}) => {
  const token = localStorage.getItem("token");
  if (token) {
    if (!options.headers) {
      options.headers = new Headers({ Accept: "application/json" });
    }
    options.headers.set("Authorization", `Bearer ${token}`);
  }
  return fetchUtils.fetchJson(url, options);
};

export const dataProvider = simpleRestProvider(`${API_URL}/api`, httpClient);
