#version 330

in vec3 fragPosition;
out vec4 finalColor;

uniform float time;
uniform vec3 sunDirection1;
uniform vec3 sunDirection2;

// Sky colors
const vec3 skyColorZenith = vec3(0.0, 0.7, 0.85);
const vec3 skyColorHorizon = vec3(0.95, 0.75, 0.55);
const vec3 groundColor = vec3(0.83, 0.65, 0.45);
const vec3 sunColor1 = vec3(1.0, 0.94, 0.78);
const vec3 sunColor2 = vec3(1.0, 0.78, 0.59);

const float sunSize = 0.04;

float mieScatter(float cosTheta, float g) {
    float g2 = g * g;
    float a = (1.0 - g2);
    float b = (1.0 + g2 - 2.0 * g * cosTheta);
    return (1.5 * a) / (4.0 * 3.14159 * pow(b, 1.5));
}

vec3 renderSun(vec3 viewDir, vec3 sunDir, vec3 sunCol, float size) {
    float cosAngle = dot(viewDir, sunDir);
    float angle = acos(cosAngle);

    // Sun disk
    if (angle < size) {
        float edge = smoothstep(size, size * 0.9, angle);
        return sunCol * (1.0 + edge * 2.0);
    }

    // Sun glow
    float glow = pow(max(0.0, cosAngle), 12.0);
    float corona = pow(max(0.0, cosAngle), 4.0) * 0.5;

    return sunCol * (glow * 5.0 + corona);
}

void main()
{
    vec3 viewDir = normalize(fragPosition);

    // Sky gradient
    float heightFactor = max(0.0, viewDir.y);
    float horizonFactor = 1.0 - abs(viewDir.y);

    vec3 skyColor = mix(skyColorHorizon, skyColorZenith, pow(heightFactor, 0.6));

    // Below horizon
    if (viewDir.y < 0.0) {
        skyColor = mix(skyColorHorizon, groundColor, pow(abs(viewDir.y), 0.5));
    }

    // Atmospheric scattering
    float cosTheta1 = dot(viewDir, sunDirection1);
    float cosTheta2 = dot(viewDir, sunDirection2);

    float mie1 = mieScatter(cosTheta1, 0.76) * 0.1;
    float mie2 = mieScatter(cosTheta2, 0.76) * 0.1;

    skyColor += (sunColor1 * mie1 + sunColor2 * mie2) * horizonFactor;

    // Render suns
    if (viewDir.y > -0.1) {
        vec3 sun1 = renderSun(viewDir, sunDirection1, sunColor1, sunSize);
        vec3 sun2 = renderSun(viewDir, sunDirection2, sunColor2, sunSize * 0.7);
        skyColor += sun1 + sun2;
    }

    // Heat shimmer
    if (abs(viewDir.y) < 0.2) {
        float shimmer = sin(time * 2.0 + fragPosition.x * 10.0 + fragPosition.z * 8.0) * 0.02;
        skyColor += vec3(shimmer * 0.1, shimmer * 0.05, 0.0);
    }

    finalColor = vec4(skyColor, 1.0);
}
