package graph

const Schema = `
    schema {
        query: Query
        mutation: Mutation
    }

    type Query {
        articles(status: Status): [Article!]!
        article(id: ID!): Article
    }

    type Mutation {
        createArticle(input: CreateArticleInput!): Article!
        updateArticle(id: ID!, input: UpdateArticleInput!): Article!
        publishArticle(id: ID!): Article!
        deleteArticle(id: ID!): Boolean!
    }

    type Article {
        id:        ID!
        title:     String!
        body:      String!
        author:    String!
        status:    Status!
        tags:      [String!]!
        createdAt: String!
        updatedAt: String!
    }

    enum Status {
        DRAFT
        PUBLISHED
    }

    input CreateArticleInput {
        title:  String!
        body:   String!
        author: String!
        tags:   [String!]
    }

    input UpdateArticleInput {
        title: String
        body:  String
        tags:  [String!]
    }
`
