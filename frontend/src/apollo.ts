import { ApolloClient, HttpLink, InMemoryCache } from "@apollo/client/core";

const client = new ApolloClient({
  link: new HttpLink({
    uri: "/query",
  }),
  cache: new InMemoryCache(),
});

export default client;
