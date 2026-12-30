import type { Config } from 'jest';

const config: Config = {
  testEnvironment: 'jsdom',
  transform: {
    // Local wrapper around esbuild-jest that also defines import.meta.env;
    // see jest-esbuild-transformer.cjs
    '^.+\\.(ts|tsx|js|jsx)$': '<rootDir>/jest-esbuild-transformer.cjs',
  },
  transformIgnorePatterns: [
    '/node_modules/(?!(hast-util-|rehype-|remark-|unified|unist-|vfile|property-information|comma-separated-tokens|space-separated-tokens|zwitch|bail|trough|is-plain-obj|devlop|mdast-|micromark|decode-named-character-reference|character-entities|html-void-elements|stringify-entities|ccount|escape-string-regexp|markdown-table|longest-streak|trim-lines|parse-entities|is-alphabetical|is-alphanumerical|is-decimal|is-hexadecimal|web-namespaces|hastscript|parse5|dom-serializer|domelementtype|domhandler|domutils|entities))',
  ],
  moduleNameMapper: {
    // Asset/style stubs must precede the `@/` alias — the alias rewrites
    // `@/assets/x.png` to a real path and only the first matching mapper runs.
    '\\.(css|less|scss|sass)$': '<rootDir>/__mocks__/styleMock.js',
    '\\.(jpg|jpeg|png|gif|svg|webp)(\\?raw)?$':
      '<rootDir>/__mocks__/fileMock.js',
    // Drags the app shell (routes/react-router) into jsdom; see __mocks__
    '^@/components/layout-recognize-form-field$':
      '<rootDir>/__mocks__/layout-recognize-form-field.js',
    // The app shell itself: createBrowserRouter runs at module scope and
    // needs the fetch Request global, which jsdom does not provide.
    '^@/routes$': '<rootDir>/__mocks__/routes.js',
    // Keep the OSS no-op mapping ahead of the generic `@/` mapping.
    '^@/ee/(.*)$': '<rootDir>/src/ee-stub/$1',
    '^@/ext$': '<rootDir>/src/ext',
    '^@/ext/(.*)$': '<rootDir>/src/ext/$1',
    '^@/(.*)$': '<rootDir>/src/$1',
    '^human-id$': '<rootDir>/__mocks__/human-id.js',
  },
  setupFilesAfterEnv: ['<rootDir>/jest-setup.ts'],
  collectCoverageFrom: [
    'src/**/*.{ts,tsx,js,jsx}',
    '!src/.umi/**',
    '!src/.umi-test/**',
    '!src/.umi-production/**',
    '!**/*.d.ts',
    '!coverage/**',
    '!dist/**',
    '!config/**',
    '!mock/**',
  ],
  coverageThreshold: {
    global: {
      lines: 1,
    },
  },
  testPathIgnorePatterns: ['/node_modules/', '/dist/'],
};

export default config;
