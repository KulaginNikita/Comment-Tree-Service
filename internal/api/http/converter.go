package http

import "github.com/KulaginNikita/comment-tree/internal/domain"

func toCommentResponse(comment *domain.Comment) CommentResponse {
	if comment == nil {
		return CommentResponse{}
	}

	return CommentResponse{
		ID:        comment.ID,
		ParentID:  comment.ParentID,
		Author:    comment.Author,
		Body:      comment.Body,
		CreatedAt: comment.CreatedAt,
		UpdatedAt: comment.UpdatedAt,
	}
}

func toCommentResponses(comments []domain.Comment) []CommentResponse {
	responses := make([]CommentResponse, 0, len(comments))
	for i := range comments {
		responses = append(responses, toCommentResponse(&comments[i]))
	}
	return responses
}

func toCommentNodeResponse(node *domain.CommentNode) *CommentNodeResponse {
	if node == nil {
		return nil
	}

	response := &CommentNodeResponse{
		ID:        node.ID,
		ParentID:  node.ParentID,
		Author:    node.Author,
		Body:      node.Body,
		CreatedAt: node.CreatedAt,
		UpdatedAt: node.UpdatedAt,
	}

	if len(node.Children) > 0 {
		response.Children = make([]*CommentNodeResponse, 0, len(node.Children))
		for _, child := range node.Children {
			response.Children = append(response.Children, toCommentNodeResponse(child))
		}
	}

	return response
}

func toCommentNodeResponses(nodes []*domain.CommentNode) []*CommentNodeResponse {
	responses := make([]*CommentNodeResponse, 0, len(nodes))
	for _, node := range nodes {
		responses = append(responses, toCommentNodeResponse(node))
	}
	return responses
}

func toTreeResponse(result *domain.TreeResult) TreeResponse {
	if result == nil {
		return TreeResponse{}
	}

	return TreeResponse{
		Items:   toCommentNodeResponses(result.Items),
		Total:   result.Total,
		Page:    result.Page,
		Limit:   result.Limit,
		HasNext: result.HasNext,
	}
}

func toSearchResponse(result *domain.SearchResult) SearchResponse {
	if result == nil {
		return SearchResponse{}
	}

	return SearchResponse{
		Items: toCommentResponses(result.Items),
		Total: result.Total,
		Page:  result.Page,
		Limit: result.Limit,
	}
}
