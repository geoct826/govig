package graphql

type Resolver struct{}

var Schema = `
schema {
  query: Query
  mutation: Mutation
}

type Query {
  health: HealthDetail
  session: SessionDetail
  person: PersonDetail
  persons: [PersonDetail]
  doubleBassInstruments: [DoubleBassInstrumentDetail]
  doubleBassCategories (input: InstrumentSlug!): [DoubleBassCategoryDetail]
  doubleBassExercises: [DoubleBassExerciseDetail]
  doubleBassExerciseByCategory(input: CategoryInput!): [DoubleBassExerciseDetail]
  xmlFile(fileId: String!): XmlFileDetail
}

type Mutation {
  sessionCreate(input: SessionInput!): SessionDetail
  sessionLogin(input: SessionInput!): SessionDetail
  sessionsDelete(userId: String!): Boolean!
  sessionRefresh(action: String!): SessionDetail
  personCreate (input: PersonInput!): PersonDetail
  personUpdate (input: PersonInput!): PersonDetail
  scopeCreate (input: ScopeInput!): ScopeDetail
  doubleBassInstrumentUpsert (input: DoubleBassInstrumentInput!): DoubleBassInstrumentDetail
  doubleBassCategoryUpsert (input: DoubleBassCategoryInput!): DoubleBassCategoryDetail
  doubleBassExerciseUpsert (input: DoubleBassExerciseInput!): DoubleBassExerciseDetail
  doubleBassAssignmentUpsert (input: DoubleBassAssignmentInput!): DoubleBassExerciseDetail
  xmlFileUpload(input: XmlFileUploadInput!): XmlFileDetail
}

type HealthDetail {
  status: String!
  time: String!
}

type SessionDetail {
  userId: String!
  accessToken: String!
  refreshToken: String!
  scopes: [ScopeDetail!]!
}

type PersonDetail {
  codeId: String
  email: String!
  firstName: String!
  lastName: String!
  userName: String
  userId: String
  sessionCount: Int!
  scopes: [ScopeDetail]!
}

type ScopeDetail {
  userId: String!
  model: String!
  permission: Int!
}

type DoubleBassInstrumentDetail {
  slug: String!
  name: String!
}

type DoubleBassCategoryDetail {
  slug: String!
  instrumentSlug: String!
  name: String!
  icon: String!
  color: String!
}

type DoubleBassExerciseDetail {
  id: String!
  parentId: String!
  title: String!
  description: String!
  level: String!
  notes: String!
  xmlId: String!
  categories: [String!]!
}

type XmlFileDetail {
  id: String!
  filename: String!
  contentBase64: String!
  contentBytesSize: Int!
  thumbnailSvgBase64: String!
  thumbnailBytesSize: Int!
  createdAt: String!
  updatedAt: String!
}

input SessionInput {
  userName: String!
  password: String!
  codeId: String
  code: String
}
	
input PersonInput {
  email: String!
  firstName: String!
  lastName: String!
}

input ScopeInput {
  userId: String!
  model: String!
  permission: Int!
}

input InstrumentSlug {
  slug: String!
}

input CategoryInput {
  categorySlug: String!
  instrumentSlug: String!
}

input DoubleBassInstrumentInput {
  slug: String!
  name: String!
}

input DoubleBassCategoryInput {
  slug: String!
  instrumentSlug: String!
  name: String!
  icon: String!
  color: String!
}

input DoubleBassExerciseInput { 
  id: String!
  parentId: String!
  title: String!
  description: String!
  level: String!
  notes: String!
  xmlId: String!
  categorySlug: String!
  instrumentSlug: String!
}

input DoubleBassAssignmentInput {
  exerciseId: String!
  categoryId: String!
  categorySlug: String!
  instrumentSlug: String!
}

input XmlFileUploadInput {
  id: String
  filename: String!
  contentBase64: String!
  thumbnailSvgBase64: String
}
`
