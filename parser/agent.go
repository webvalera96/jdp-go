package parser

import "jdp-go/ast"

func parseAgentDecl(l *Lexer) (ast.Agent, error) {
	l.skipWSComments()
	if l.consumeKeyword("any") {
		return ast.Agent{Kind: ast.AgentAny}, nil
	}
	if l.consumeKeyword("none") {
		return ast.Agent{Kind: ast.AgentNone}, nil
	}
	if l.consumeIf('{') {
		b, err := parseAgentBlock(l)
		if err != nil {
			return ast.Agent{}, err
		}
		if err := l.must('}'); err != nil {
			return ast.Agent{}, err
		}
		return ast.Agent{Kind: ast.AgentBlockKind, Block: b}, nil
	}
	return ast.Agent{}, errAt(l, "expected agent any|none|{")
}

func parseAgentBlock(l *Lexer) (*ast.AgentBlock, error) {
	out := &ast.AgentBlock{}
	l.skipWSComments()
	switch {
	case l.consumeKeyword("kubernetes"):
		k, err := parseKubernetesAgent(l)
		if err != nil {
			return nil, err
		}
		out.Kubernetes = k
		return out, nil
	case l.consumeKeyword("docker"):
		d, err := parseDockerAgent(l)
		if err != nil {
			return nil, err
		}
		out.Docker = d
		return out, nil
	case l.consumeKeyword("dockerfile"):
		d, err := parseDockerfileAgent(l)
		if err != nil {
			return nil, err
		}
		out.Dockerfile = d
		return out, nil
	case l.consumeKeyword("node"):
		n, err := parseNodeAgent(l)
		if err != nil {
			return nil, err
		}
		out.Node = n
		return out, nil
	case l.consumeKeyword("label"):
		s, err := parseStringValue(l)
		if err != nil {
			return nil, err
		}
		out.Label = s
		return out, nil
	default:
		return nil, errAt(l, "unknown agent block")
	}
}

func parseKubernetesAgent(l *Lexer) (*ast.KubernetesAgent, error) {
	k := &ast.KubernetesAgent{}
	if l.consumeIf('{') {
		for {
			l.skipWSComments()
			if l.peek() == '}' {
				l.i++
				break
			}
			if l.consumeKeyword("defaultContainer") {
				s, err := parseStringValue(l)
				if err != nil {
					return nil, err
				}
				k.DefaultContainer = s
				continue
			}
			if l.consumeKeyword("yaml") {
				s, err := parseStringValue(l)
				if err != nil {
					return nil, err
				}
				k.YAML = s
				continue
			}
			if l.consumeKeyword("yamlFile") {
				s, err := parseStringValue(l)
				if err != nil {
					return nil, err
				}
				k.YAMLFile = s
				continue
			}
			return nil, errAt(l, "unknown kubernetes agent field")
		}
		return k, nil
	}
	return nil, errAt(l, "kubernetes agent expects {")
}

func parseDockerAgent(l *Lexer) (*ast.DockerAgent, error) {
	d := &ast.DockerAgent{}
	if l.consumeIf('{') {
		for {
			l.skipWSComments()
			if l.peek() == '}' {
				l.i++
				break
			}
			if l.consumeKeyword("reuseNode") {
				b, err := parseBoolLit(l)
				if err != nil {
					return nil, err
				}
				d.ReuseNode = &b
				continue
			}
			if l.consumeKeyword("image") {
				s, err := parseStringValue(l)
				if err != nil {
					return nil, err
				}
				d.Image = s
				continue
			}
			if l.consumeKeyword("label") {
				s, err := parseStringValue(l)
				if err != nil {
					return nil, err
				}
				d.Label = s
				continue
			}
			if l.consumeKeyword("args") {
				s, err := parseStringValue(l)
				if err != nil {
					return nil, err
				}
				d.Args = s
				continue
			}
			if l.consumeKeyword("registryUrl") {
				s, err := parseStringValue(l)
				if err != nil {
					return nil, err
				}
				d.RegistryURL = s
				continue
			}
			if l.consumeKeyword("registryCredentialsId") {
				s, err := parseStringValue(l)
				if err != nil {
					return nil, err
				}
				d.RegistryCredentialsID = s
				continue
			}
			if l.consumeKeyword("customWorkspace") {
				s, err := parseStringValue(l)
				if err != nil {
					return nil, err
				}
				d.CustomWorkspace = s
				continue
			}
			return nil, errAt(l, "unknown docker agent field")
		}
		return d, nil
	}
	s, err := parseStringValue(l)
	if err != nil {
		return nil, err
	}
	d.Image = s
	return d, nil
}

func parseDockerfileAgent(l *Lexer) (*ast.DockerfileAgent, error) {
	d := &ast.DockerfileAgent{}
	if err := l.must('{'); err != nil {
		return nil, err
	}
	for {
		l.skipWSComments()
		if l.peek() == '}' {
			l.i++
			break
		}
		if l.consumeKeyword("reuseNode") {
			b, err := parseBoolLit(l)
			if err != nil {
				return nil, err
			}
			d.ReuseNode = &b
			continue
		}
		if l.consumeKeyword("filename") {
			s, err := parseStringValue(l)
			if err != nil {
				return nil, err
			}
			d.Filename = s
			continue
		}
		if l.consumeKeyword("dir") {
			s, err := parseStringValue(l)
			if err != nil {
				return nil, err
			}
			d.Dir = s
			continue
		}
		if l.consumeKeyword("label") {
			s, err := parseStringValue(l)
			if err != nil {
				return nil, err
			}
			d.Label = s
			continue
		}
		if l.consumeKeyword("additionalBuildArgs") {
			s, err := parseStringValue(l)
			if err != nil {
				return nil, err
			}
			d.AdditionalBuildArgs = s
			continue
		}
		if l.consumeKeyword("args") {
			s, err := parseStringValue(l)
			if err != nil {
				return nil, err
			}
			d.Args = s
			continue
		}
		if l.consumeKeyword("customWorkspace") {
			s, err := parseStringValue(l)
			if err != nil {
				return nil, err
			}
			d.CustomWorkspace = s
			continue
		}
		return nil, errAt(l, "unknown dockerfile agent field")
	}
	return d, nil
}

func parseNodeAgent(l *Lexer) (*ast.NodeAgent, error) {
	n := &ast.NodeAgent{}
	if err := l.must('{'); err != nil {
		return nil, err
	}
	for {
		l.skipWSComments()
		if l.peek() == '}' {
			l.i++
			break
		}
		if l.consumeKeyword("label") {
			s, err := parseStringValue(l)
			if err != nil {
				return nil, err
			}
			n.Label = s
			continue
		}
		if l.consumeKeyword("customWorkspace") {
			s, err := parseStringValue(l)
			if err != nil {
				return nil, err
			}
			n.CustomWorkspace = s
			continue
		}
		return nil, errAt(l, "unknown node agent field")
	}
	return n, nil
}
