import { Admin, Resource } from "react-admin";
import authProvider from "./providers/authProvider";
import { dataProvider } from "./providers/dataProvider";
import { UserList, UserShow, UserEdit, UserCreate } from "./pages/users";

function App() {
  return (
    <Admin
      authProvider={authProvider}
      dataProvider={dataProvider}
      defaultTheme="light"
      title="Admin Panel"
    >
      <Resource
        name="users"
        list={UserList}
        show={UserShow}
        edit={UserEdit}
        create={UserCreate}
      />
    </Admin>
  );
}

export default App;
