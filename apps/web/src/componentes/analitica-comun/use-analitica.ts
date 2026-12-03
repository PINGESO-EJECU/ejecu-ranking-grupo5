import { useQuery } from "@tanstack/react-query";

import {
  obtenerMargenes,
  obtenerRanking,
  obtenerRentabilidad,
  type RangoAnalitica,
} from "../../api/analitica";

export function useRanking(rango: RangoAnalitica, limite: number) {
  return useQuery({
    queryKey: ["analitica", "ranking", rango.desde, rango.hasta, limite],
    queryFn: () => obtenerRanking({ ...rango, limite }),
  });
}

export function useMargenes(rango: RangoAnalitica, limite: number) {
  return useQuery({
    queryKey: ["analitica", "margenes", rango.desde, rango.hasta, limite],
    queryFn: () => obtenerMargenes({ ...rango, limite }),
  });
}

export function useRentabilidad(rango: RangoAnalitica) {
  return useQuery({
    queryKey: ["analitica", "rentabilidad", rango.desde, rango.hasta],
    queryFn: () => obtenerRentabilidad(rango),
  });
}
