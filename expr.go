package main

type ExprVisitor interface {
	VisitBinaryExpr(*Binary) any
	VisitGroupingExpr(*Grouping) any
	VisitLiteralExpr(*Literal) any
	VisitUnaryExpr(*Unary) any
}

type Expr interface {
	exprNode()
	Accept(ExprVisitor) any
}

type Binary struct {
	left Expr
	operator Token
	right Expr
}

func (e *Binary) exprNode() {}

func (e *Binary) Accept(v ExprVisitor) any {
	return v.VisitBinaryExpr(e)
}

type Grouping struct {
	expression Expr
}

func (e *Grouping) exprNode() {}

func (e *Grouping) Accept(v ExprVisitor) any {
	return v.VisitGroupingExpr(e)
}

type Literal struct {
	value any
}

func (e *Literal) exprNode() {}

func (e *Literal) Accept(v ExprVisitor) any {
	return v.VisitLiteralExpr(e)
}

type Unary struct {
	operator Token
	right Expr
}

func (e *Unary) exprNode() {}

func (e *Unary) Accept(v ExprVisitor) any {
	return v.VisitUnaryExpr(e)
}
