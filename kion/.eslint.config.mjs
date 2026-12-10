
import { defineConfig } from "eslint/config";
import globals from "globals";
import babelParser from "@babel/eslint-parser";
// import reactHooks from 'eslint-plugin-react-hooks';
// import reactRefresh from 'eslint-plugin-react-refresh';
import tsParser from "@typescript-eslint/parser";
import js from "@eslint/js";
import { FlatCompat } from "@eslint/eslintrc";


const compat = new FlatCompat({
	recommendedConfig: js.configs.recommended,
	allConfig: js.configs.all
});

export default defineConfig([{
	extends: compat.extends("eslint:recommended"),

	languageOptions: {
		globals: {
			...globals.browser,
			...globals.node,
			...globals.jasmine,
			...globals.protractor,
			...globals.worker,
		},
		parser: babelParser,
		ecmaVersion: 2020,
		sourceType: "module",
		parserOptions: {
			requireConfigFile: false,
			sourceType: "module",
			ecmaFeatures: {
				impliedStrict: true,
				jsx: true,
			},
			babelOptions: {
				presets: ["@babel/preset-env"],
				parserOpts: {
					plugins: ["jsx"],
				},
			},
		},
	},
	rules: {
		indent: ["error", "tab"],
		"linebreak-style": ["error", "unix"],
		quotes: "off",
		semi: ["error", "always"],
		"no-mixed-spaces-and-tabs": ["error", "smart-tabs"],
		"no-unused-vars": ["error", {
			argsIgnorePattern: "^_",
			caughtErrorsIgnorePattern: "^_",
		}],
		"no-useless-escape": "off",
		"no-trailing-spaces": "error",
		curly: "off",
		eqeqeq: "off",
		"brace-style": ["error", "1tbs"],
		"space-in-parens": ["error", "never"],
		"array-bracket-spacing": ["error", "never"],
		"object-curly-spacing": "off",
		"space-before-function-paren": ["error", "never"],
		"space-infix-ops": ["error"],
		"no-multi-spaces": ["error"],
		"arrow-spacing": ["error"],
		"max-depth": ["error", {
			max: 4,
		}],
		"max-nested-callbacks": ["error", {
			max: 4,
		}],
		"max-len": ["error", {
			code: 72,
			tabWidth: 4,
			ignoreComments: false,
			ignoreTrailingComments: false,
			ignoreUrls: false,
			ignoreStrings: false,
			ignoreTemplateLiterals: true,
			ignoreRegExpLiterals: true,
		}],
		"max-lines": ["error", {
			max: 800,
		}],
		complexity: ["error", {
			max: 10,
		}],
	},
}, {
	files: ["**/*.ts", "**/*.tsx"],
	extends: compat.extends(
		"plugin:@typescript-eslint/recommended",
		"eslint:recommended",
	),
	languageOptions: {
		parser: tsParser,
		ecmaVersion: 2020,
		sourceType: "module",
		parserOptions: {
			ecmaFeatures: {
				legacyDecorators: true,
			},
		},
	},
	rules: {
		"@typescript-eslint/no-explicit-any": "off",
		"@typescript-eslint/explicit-module-boundary-types": "off",
		"@typescript-eslint/no-unused-vars": ["error", {
			argsIgnorePattern: "^_",
			caughtErrorsIgnorePattern: "^_",
		}],
	},
}]);
