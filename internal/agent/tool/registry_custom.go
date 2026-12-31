//
//  Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
//
//  Licensed under the Apache License, Version 2.0 (the "License");
//  you may not use this file except in compliance with the License.
//  You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software
//  distributed under the License is distributed on an "AS IS" BASIS,
//  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//  See the License for the specific language governing permissions and
//  limitations under the License.
//

package tool

import (
	einotool "github.com/cloudwego/eino/components/tool"
)

func init() {
	registry["crawler"] = buildCrawlerTool
	registry["web_crawler"] = buildCrawlerTool
	registry["search_metadata"] = buildCanvasMetadataSearchTool
	registry["navigate_structure"] = buildCanvasNavigateStructureTool
	canvasToolNames["navigatestructure"] = "navigate_structure"
	canvasToolNames["searchmetadata"] = "search_metadata"
}

func buildCrawlerTool(params map[string]any) (einotool.BaseTool, error) {
	cfg := CrawlerConfig{}
	if v, ok := stringParam(params, "query"); ok {
		cfg.Query = v
	} else if v, ok := stringParam(params, "url"); ok {
		cfg.Query = v
	}
	if v, ok := stringParam(params, "extract_type"); ok {
		cfg.ExtractType = v
	}
	if v, ok := stringParam(params, "proxy"); ok {
		cfg.Proxy = v
	}
	if v, ok := intParam(params, "max_depth"); ok {
		cfg.MaxDepth = v
	}
	if v, ok := intParam(params, "max_pages"); ok {
		cfg.MaxPages = v
	}
	return NewCrawlerToolWithConfig(nil, cfg), nil
}
