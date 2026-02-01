# Weather by CEP

API em Go para consultar a temperatura atual a partir de um CEP brasileiro, utilizando ViaCEP e WeatherAPI, seguindo princípios de Clean Architecture.

### Funcionalidades

 - Validação de CEP (8 dígitos numéricos)
 - Consulta de endereço via ViaCEP
 - Consulta de clima via WeatherAPI
 - Retorno de temperatura em:
    - Celsius
    - Fahrenheit
    - Kelvin

### Deploy

O projeto está hospedado em Google Cloud disponivel pelo link: [weather-by-cep](https://weather-by-cep-nh7ljfolmq-uc.a.run.app/)

Para consultar um CEP passe o mesmo como parâmetro na URL por exemplo: *exemplo.com/?cep=00000000*
