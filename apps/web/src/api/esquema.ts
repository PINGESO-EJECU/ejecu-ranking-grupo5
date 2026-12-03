export interface components {
  schemas: {
    Ejemplo: {
      id: string;
      nombre: string;
      descripcion: string;
      creadoEn: string;
    };
    ListadoEjemplos: {
      ejemplos: components["schemas"]["Ejemplo"][];
    };
    CrearEjemplo: {
      nombre: string;
      descripcion?: string;
    };
    RankingProducto: {
      posicion: number;
      productoId: string;
      sku: string;
      nombre: string;
      unidades: number;
      ingresos: number;
      lineas: number;
    };
    Ranking: {
      desde: string;
      hasta: string;
      criterio: string;
      calculadoEn: string;
      versionRegla: number;
      ventasConsideradas: number;
      unidadesConsideradas: number;
      omitidos: number;
      productos: components["schemas"]["RankingProducto"][];
    };
    TotalesMargen: {
      ingresos: number;
      costo: number;
      margen: number;
      margenPorcentajeBps: number;
    };
    MargenProducto: {
      posicion: number;
      productoId: string;
      sku: string;
      nombre: string;
      unidades: number;
      ingresos: number;
      costo: number;
      margen: number;
      margenPorcentajeBps: number;
      lineas: number;
    };
    Margenes: {
      desde: string;
      hasta: string;
      calculadoEn: string;
      versionRegla: number;
      ventasConsideradas: number;
      unidadesConsideradas: number;
      omitidos: number;
      totales: components["schemas"]["TotalesMargen"];
      productos: components["schemas"]["MargenProducto"][];
    };
    Rentabilidad: {
      desde: string;
      hasta: string;
      calculadoEn: string;
      versionRegla: number;
      ventasConsideradas: number;
      unidadesConsideradas: number;
      omitidos: number;
      ingresos: number;
      costo: number;
      margen: number;
      margenPorcentajeBps: number;
    };
    Problema: {
      type?: string;
      title: string;
      status?: number;
      detail?: string;
    };
  };
}

export interface paths {
  "/api/v1/ejemplos": {
    get: {
      responses: {
        200: {
          content: {
            "application/json": components["schemas"]["ListadoEjemplos"];
          };
        };
        500: {
          content: {
            "application/problem+json": components["schemas"]["Problema"];
          };
        };
      };
    };
    post: {
      requestBody: {
        content: {
          "application/json": components["schemas"]["CrearEjemplo"];
        };
      };
      responses: {
        201: {
          content: {
            "application/json": components["schemas"]["Ejemplo"];
          };
        };
        400: {
          content: {
            "application/problem+json": components["schemas"]["Problema"];
          };
        };
        422: {
          content: {
            "application/problem+json": components["schemas"]["Problema"];
          };
        };
        500: {
          content: {
            "application/problem+json": components["schemas"]["Problema"];
          };
        };
      };
    };
  };
  "/api/v1/rankings/productos": {
    get: {
      parameters: {
        query: {
          desde: string;
          hasta: string;
          limite?: number;
        };
      };
      responses: {
        200: {
          content: {
            "application/json": components["schemas"]["Ranking"];
          };
        };
        422: {
          content: {
            "application/problem+json": components["schemas"]["Problema"];
          };
        };
        500: {
          content: {
            "application/problem+json": components["schemas"]["Problema"];
          };
        };
        503: {
          content: {
            "application/problem+json": components["schemas"]["Problema"];
          };
        };
      };
    };
  };
  "/api/v1/margenes/productos": {
    get: {
      parameters: {
        query: {
          desde: string;
          hasta: string;
          limite?: number;
        };
      };
      responses: {
        200: {
          content: {
            "application/json": components["schemas"]["Margenes"];
          };
        };
        422: {
          content: {
            "application/problem+json": components["schemas"]["Problema"];
          };
        };
        500: {
          content: {
            "application/problem+json": components["schemas"]["Problema"];
          };
        };
        503: {
          content: {
            "application/problem+json": components["schemas"]["Problema"];
          };
        };
      };
    };
  };
  "/api/v1/rentabilidades": {
    get: {
      parameters: {
        query: {
          desde: string;
          hasta: string;
        };
      };
      responses: {
        200: {
          content: {
            "application/json": components["schemas"]["Rentabilidad"];
          };
        };
        422: {
          content: {
            "application/problem+json": components["schemas"]["Problema"];
          };
        };
        500: {
          content: {
            "application/problem+json": components["schemas"]["Problema"];
          };
        };
        503: {
          content: {
            "application/problem+json": components["schemas"]["Problema"];
          };
        };
      };
    };
  };
}
